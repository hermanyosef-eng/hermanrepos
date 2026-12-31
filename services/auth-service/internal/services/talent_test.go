package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

// memTalent menyimpan satu job dan satu profil, cukup untuk aturan yang diuji di sini.
type memTalent struct {
	TalentStore
	job     models.TalentJob
	profile models.TalentProfile
}

func (m *memTalent) Job(context.Context, string) (models.TalentJob, error) { return m.job, nil }
func (m *memTalent) CustomerJobs(context.Context, string) ([]models.TalentJob, error) {
	return []models.TalentJob{m.job}, nil
}
func (m *memTalent) ByID(context.Context, string) (models.TalentProfile, error) { return m.profile, nil }
func (m *memTalent) SetJobStatus(_ context.Context, _ string, from []string, to, _ string) error {
	for _, f := range from {
		if m.job.Status == f {
			m.job.Status = to
			return nil
		}
	}
	return repository.ErrState
}
func (m *memTalent) SetStatus(_ context.Context, _ string, _ []string, to, _ string) error {
	m.profile.Status = to
	return nil
}

type talentUsers map[string]models.User

func (u talentUsers) ByID(_ context.Context, id string) (models.User, error)  { return u[id], nil }
func (u talentUsers) ActiveAdmins(context.Context) ([]models.User, error) { return nil, nil }

type quietInbox struct{ TalentInbox }

func (quietInbox) SaveNotifications(context.Context, string, []models.Notification) error { return nil }

func talentService() (*Talent, *memTalent, talentUsers) {
	phone := "+628111"
	store := &memTalent{
		job:     models.TalentJob{ID: "j", CustomerID: "cust", TalentUserID: "tal", Status: models.JobRequested, Date: "2030-05-10"},
		profile: models.TalentProfile{ID: "p", UserID: "tal", Name: "DJ Sari", Status: models.TalentPending},
	}
	users := talentUsers{
		"cust": {ID: "cust", FullName: "Budi Santoso", Email: "budi@contoh.test", Phone: &phone, IsActive: true},
		"tal":  {ID: "tal", FullName: "Sari Dewi", Email: "sari@contoh.test", Phone: &phone, IsActive: true},
	}
	s := NewTalent(store, users, quietInbox{}, nil, "http://api.test", config.Region{Timezone: "Asia/Jakarta", Currency: "IDR"})
	s.now = func() time.Time { return time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC) }
	return s, store, users
}

func TestKontakBaruTerbukaSetelahJobDiterima(t *testing.T) {
	s, store, _ := talentService()
	jobs, err := s.CustomerJobs(context.Background(), "cust")
	require.NoError(t, err)
	assert.Equal(t, models.Contact{Name: "DJ Sari"}, jobs[0].Other)

	store.job.Status = models.JobConfirmed
	jobs, err = s.CustomerJobs(context.Background(), "cust")
	require.NoError(t, err)
	assert.Equal(t, models.Contact{Name: "DJ Sari", Email: "sari@contoh.test", Phone: "+628111"}, jobs[0].Other)
}

func TestHanyaPihakTerkaitYangBisaMengubahJob(t *testing.T) {
	ctx := context.Background()
	s, store, _ := talentService()
	assert.ErrorIs(t, s.Answer(ctx, "cust", "j", models.JobConfirmed, ""), repository.ErrNotFound, "customer tidak bisa menerima job sendiri")
	assert.ErrorIs(t, s.Cancel(ctx, "orang-lain", "j"), repository.ErrNotFound)
	assert.ErrorIs(t, s.Answer(ctx, "tal", "j", models.JobCompleted, ""), ErrForbiddenStep, "belum tanggalnya")
	require.NoError(t, s.Answer(ctx, "tal", "j", models.JobConfirmed, ""))
	assert.ErrorIs(t, s.Answer(ctx, "tal", "j", models.JobRejected, "batal"), repository.ErrState, "yang sudah diterima tidak bisa ditolak")
	require.NoError(t, s.Cancel(ctx, "cust", "j"))
	assert.Equal(t, models.JobCancelled, store.job.Status)

	store.job.Status, store.job.Date = models.JobConfirmed, "2030-05-01"
	assert.ErrorIs(t, s.Cancel(ctx, "tal", "j"), ErrForbiddenStep, "hari-H tidak bisa dibatalkan")
	require.NoError(t, s.Answer(ctx, "tal", "j", models.JobCompleted, ""))
}

func TestProfilBaruTayangSetelahIdentitasTerverifikasi(t *testing.T) {
	ctx := context.Background()
	s, store, users := talentService()
	assert.ErrorIs(t, s.Moderate(ctx, "p", models.TalentPublished, ""), ErrKYCMissing)
	assert.Equal(t, models.TalentPending, store.profile.Status)

	verified := models.KYCVerified
	u := users["tal"]
	u.KYCStatus = &verified
	users["tal"] = u
	require.NoError(t, s.Moderate(ctx, "p", models.TalentPublished, ""))
	assert.Equal(t, models.TalentPublished, store.profile.Status)

	var invalid InvalidError
	assert.ErrorAs(t, s.Moderate(ctx, "p", models.TalentHidden, ""), &invalid, "menyembunyikan butuh alasan")
}

func (m *memTalent) DueReminders(context.Context) ([]models.Reminder, error) {
	return []models.Reminder{{UserID: "tal", Until: time.Date(2030, 6, 1, 0, 0, 0, 0, time.UTC), Stage: 1}, {UserID: "tal", Stage: 3}}, nil
}

type spyBus struct{ subjects []string }

func (b *spyBus) Publish(_ context.Context, _ string, data any) error {
	b.subjects = append(b.subjects, data.(events.Notification).Subject)
	return nil
}

func TestPengingatBadgeMengirimEmail(t *testing.T) {
	s, _, _ := talentService()
	bus := &spyBus{}
	s.UseBus(bus)
	require.NoError(t, s.Remind(context.Background()))
	assert.Equal(t, []string{"Badge verified akan habis", "Badge verified sudah habis"}, bus.subjects)
}
