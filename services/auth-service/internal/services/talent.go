package services

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"uuid"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/storage"
)

// TalentStore menyimpan data talent. Implementasinya repository.Talent.
type TalentStore interface {
	ByUser(ctx context.Context, userID string) (models.TalentProfile, error)
	ByID(ctx context.Context, id string) (models.TalentProfile, error)
	Published(ctx context.Context, slug string) (models.TalentProfile, error)
	Detail(ctx context.Context, p models.TalentProfile) (models.TalentDetail, error)
	List(ctx context.Context, f models.TalentFilter) (models.TalentPage, error)
	Save(ctx context.Context, userID, slug string, in models.TalentInput) (models.TalentProfile, error)
	SetPhoto(ctx context.Context, userID, url string) (string, error)
	SetAvailability(ctx context.Context, userID, value string) error
	SetStatus(ctx context.Context, id string, from []string, to, reason string) error
	AddPackage(ctx context.Context, profileID, currency string, in models.PackageInput) error
	UpdatePackage(ctx context.Context, profileID, id string, in models.PackageInput) error
	RemovePackage(ctx context.Context, profileID, id string) error
	AddPortfolio(ctx context.Context, profileID, url, kind, caption string) error
	RemovePortfolio(ctx context.Context, profileID, id string) (string, error)
	AdminList(ctx context.Context, status string) ([]models.TalentAdminRow, error)
	CreateJob(ctx context.Context, profileID, customerID string, in models.JobInput) (string, error)
	CustomerJobs(ctx context.Context, customerID string) ([]models.TalentJob, error)
	TalentJobs(ctx context.Context, userID string) ([]models.TalentJob, error)
	Job(ctx context.Context, id string) (models.TalentJob, error)
	SetJobStatus(ctx context.Context, id string, from []string, to, reason string) error
}

// TalentInbox adalah bagian chat dan notifikasi yang dipakai talent. Implementasinya repository.Inbox.
type TalentInbox interface {
	SaveNotifications(ctx context.Context, eventID string, list []models.Notification) error
	OpenTalentConversation(ctx context.Context, c models.Conversation) (models.Conversation, error)
}

var (
	ErrNotCustomer      = errors.New("hanya akun customer yang bisa menjadi talent")
	ErrTalentIncomplete = errors.New("profil belum lengkap")
	ErrTalentFull       = errors.New("talent sedang penuh")
	ErrOwnTalent        = errors.New("profil milik sendiri")
	ErrForbiddenStep    = errors.New("perubahan status tidak diizinkan")

	talentImageRe = regexp.MustCompile(`^talent-[a-z0-9-]+\.(jpg|png|webp)$`)
)

const (
	talentLink     = "/talent/dashboard"
	talentJobsLink = "/talent/dashboard?tab=jobs"
	customerJobs   = "/talent/jobs"
)

// Talent berisi direktori jasa kreatif dan permintaan job-nya. Pembayaran diurus di luar platform.
type Talent struct {
	store    TalentStore
	users    UserReader
	inbox    TalentInbox
	files    storage.Provider
	mediaURL string
	region   config.Region
	now      func() time.Time
}

func NewTalent(store TalentStore, users UserReader, inbox TalentInbox, files storage.Provider, publicAPIURL string, region config.Region) *Talent {
	return &Talent{store, users, inbox, files, strings.TrimRight(publicAPIURL, "/") + "/media/", region, time.Now}
}

// today adalah tanggal hari ini di zona waktu deployment.
func (s *Talent) today() string {
	zone, err := time.LoadLocation(s.region.Timezone)
	if err != nil {
		zone = time.UTC
	}
	return s.now().In(zone).Format(time.DateOnly)
}

// currency mengikuti negara dokumen identitas talent, lalu negara pendaftarannya, lalu wilayah deployment.
func (s *Talent) currency(u models.User) string {
	for _, code := range []string{deref(u.KYCCountry), deref(u.RegisteredCountry)} {
		if i := slices.IndexFunc(config.Countries, func(c config.Country) bool { return c.Code == code }); i >= 0 {
			return config.Countries[i].Currency
		}
	}
	return s.region.Currency
}

func (s *Talent) Directory(ctx context.Context, f models.TalentFilter) (models.TalentPage, error) {
	return s.store.List(ctx, f)
}

func (s *Talent) Public(ctx context.Context, slug string) (models.TalentDetail, error) {
	p, err := s.store.Published(ctx, slug)
	if err != nil {
		return models.TalentDetail{}, err
	}
	return s.store.Detail(ctx, p)
}

func (s *Talent) Mine(ctx context.Context, userID string) (models.TalentDetail, error) {
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return models.TalentDetail{}, err
	}
	return s.store.Detail(ctx, p)
}

// Save membuat atau memperbarui profil. Profil yang sudah tayang tetap tayang; admin bisa menurunkannya.
func (s *Talent) Save(ctx context.Context, userID string, in models.TalentInput) (models.TalentDetail, error) {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return models.TalentDetail{}, err
	}
	if u.Role != models.RoleCustomer {
		return models.TalentDetail{}, ErrNotCustomer
	}
	if errs := in.Normalize(); len(errs) > 0 {
		return models.TalentDetail{}, InvalidError(errs)
	}
	p, err := s.store.Save(ctx, userID, slugFor(in.Name), in)
	if err != nil {
		return models.TalentDetail{}, err
	}
	return s.store.Detail(ctx, p)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// slugFor diberi akhiran acak, jadi dua talent boleh bernama sama.
func slugFor(name string) string {
	base := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if base == "" {
		base = "talent"
	}
	return base + "-" + strings.ToLower(rand.Text()[:6])
}

// Submit mengajukan profil ke admin. Email dan telepon harus terverifikasi, identitas sudah dikirim, dan profil punya foto serta paket.
func (s *Talent) Submit(ctx context.Context, userID string) error {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	d, err := s.Mine(ctx, userID)
	if err != nil {
		return err
	}
	switch {
	case !u.IsVerified:
		return ErrEmailUnverified
	case !u.PhoneVerified:
		return ErrPhoneUnverified
	case !u.KYCSubmitted():
		return ErrKYCMissing
	case d.PhotoURL == "" || len(d.Packages) == 0:
		return ErrTalentIncomplete
	}
	return s.store.SetStatus(ctx, d.ID, []string{models.TalentDraft, models.TalentRejected}, models.TalentPending, "")
}

func (s *Talent) SetAvailability(ctx context.Context, userID, value string) error {
	if value != "AVAILABLE" && value != "FULL" {
		return InvalidError{"Status ketersediaan harus AVAILABLE atau FULL"}
	}
	return s.store.SetAvailability(ctx, userID, value)
}

func (s *Talent) AddPackage(ctx context.Context, userID string, in models.PackageInput) error {
	if errs := in.Normalize(); len(errs) > 0 {
		return InvalidError(errs)
	}
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return err
	}
	return s.store.AddPackage(ctx, p.ID, s.currency(u), in)
}

func (s *Talent) UpdatePackage(ctx context.Context, userID, id string, in models.PackageInput) error {
	if errs := in.Normalize(); len(errs) > 0 {
		return InvalidError(errs)
	}
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return err
	}
	return s.store.UpdatePackage(ctx, p.ID, id, in)
}

func (s *Talent) RemovePackage(ctx context.Context, userID, id string) error {
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return err
	}
	return s.store.RemovePackage(ctx, p.ID, id)
}

func (s *Talent) saveFile(ctx context.Context, fileName string, r io.Reader) (string, error) {
	name, err := saveImage(ctx, s.files, "talent-", fileName, r, MaxAvatarBytes)
	return s.mediaURL + name, err
}

// deleteFile hanya menghapus gambar buatan saveFile.
func (s *Talent) deleteFile(ctx context.Context, url string) {
	if name := path.Base(url); strings.HasPrefix(url, s.mediaURL) && talentImageRe.MatchString(name) {
		if err := s.files.Delete(ctx, name); err != nil && !errors.Is(err, storage.ErrNotFound) {
			slog.Warn("foto talent lama belum terhapus", "file", name, "err", err)
		}
	}
}

func (s *Talent) SetPhoto(ctx context.Context, userID, fileName string, r io.Reader) error {
	if _, err := s.store.ByUser(ctx, userID); err != nil {
		return err
	}
	url, err := s.saveFile(ctx, fileName, r)
	if err != nil {
		return err
	}
	old, err := s.store.SetPhoto(ctx, userID, url)
	if err != nil {
		s.deleteFile(ctx, url)
		return err
	}
	s.deleteFile(ctx, old)
	return nil
}

func (s *Talent) AddPortfolioImage(ctx context.Context, userID, fileName string, r io.Reader) error {
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return err
	}
	url, err := s.saveFile(ctx, fileName, r)
	if err != nil {
		return err
	}
	if err := s.store.AddPortfolio(ctx, p.ID, url, models.PortfolioImage, ""); err != nil {
		s.deleteFile(ctx, url)
		return err
	}
	return nil
}

func (s *Talent) AddPortfolioLink(ctx context.Context, userID string, in models.PortfolioLinkInput) error {
	if errs := in.Normalize(); len(errs) > 0 {
		return InvalidError(errs)
	}
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return err
	}
	return s.store.AddPortfolio(ctx, p.ID, in.URL, models.PortfolioLink, in.Caption)
}

func (s *Talent) RemovePortfolio(ctx context.Context, userID, id string) error {
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return err
	}
	url, err := s.store.RemovePortfolio(ctx, p.ID, id)
	if err == nil {
		s.deleteFile(ctx, url)
	}
	return err
}

func (s *Talent) AdminList(ctx context.Context, status string) ([]models.TalentAdminRow, error) {
	return s.store.AdminList(ctx, status)
}

// Moderate: admin menayangkan, menolak, atau menyembunyikan profil. Menayangkan butuh identitas yang sudah terverifikasi.
func (s *Talent) Moderate(ctx context.Context, id, status, reason string) error {
	reason = strings.TrimSpace(reason)
	from := map[string][]string{
		models.TalentPublished: {models.TalentPending, models.TalentHidden},
		models.TalentRejected:  {models.TalentPending},
		models.TalentHidden:    {models.TalentPublished},
	}[status]
	if from == nil {
		return InvalidError{"Status harus PUBLISHED, REJECTED, atau HIDDEN"}
	}
	if status != models.TalentPublished && (reason == "" || len(reason) > 500) {
		return InvalidError{"Alasan wajib diisi, maksimal 500 karakter"}
	}
	p, err := s.store.ByID(ctx, id)
	if err != nil {
		return err
	}
	if status == models.TalentPublished {
		u, err := s.users.ByID(ctx, p.UserID)
		if err != nil {
			return err
		}
		if deref(u.KYCStatus) != models.KYCVerified {
			return ErrKYCMissing
		}
		reason = ""
	}
	if err := s.store.SetStatus(ctx, id, from, status, reason); err != nil {
		return err
	}
	title := map[string]string{models.TalentPublished: "Profil talent kamu tayang", models.TalentRejected: "Profil talent ditolak", models.TalentHidden: "Profil talent disembunyikan"}[status]
	s.notify(ctx, p.UserID, title, shorten(reason), talentLink)
	return nil
}

// notify tidak menggagalkan perubahan yang sudah tersimpan.
func (s *Talent) notify(ctx context.Context, userID, title, body, link string) {
	err := s.inbox.SaveNotifications(ctx, uuid.NewV4().String(), []models.Notification{{UserID: userID, Type: "talent", Title: title, Body: body, LinkURL: link}})
	if err != nil {
		slog.Error("notifikasi talent gagal disimpan", "err", err)
	}
}

// RequestJob mengajukan job ke talent yang tayang. Harga dan durasi mengikuti paketnya.
func (s *Talent) RequestJob(ctx context.Context, customerID, slug string, in models.JobInput) (models.TalentJob, error) {
	if errs := in.Normalize(s.today()); len(errs) > 0 {
		return models.TalentJob{}, InvalidError(errs)
	}
	u, err := s.users.ByID(ctx, customerID)
	if err != nil {
		return models.TalentJob{}, err
	}
	if !u.IsVerified {
		return models.TalentJob{}, ErrEmailUnverified
	}
	p, err := s.store.Published(ctx, slug)
	switch {
	case err != nil:
		return models.TalentJob{}, err
	case p.UserID == customerID:
		return models.TalentJob{}, ErrOwnTalent
	case p.Availability != "AVAILABLE":
		return models.TalentJob{}, ErrTalentFull
	}
	id, err := s.store.CreateJob(ctx, p.ID, customerID, in)
	if err != nil {
		return models.TalentJob{}, err
	}
	j, err := s.store.Job(ctx, id)
	if err != nil {
		return j, err
	}
	s.notify(ctx, p.UserID, "Ada permintaan job baru", j.Title+" · "+j.Date, talentJobsLink)
	return j, nil
}

// withContacts mengisi nama pihak lain, dan kontaknya kalau job sudah diterima (keputusan T2).
func (s *Talent) withContacts(ctx context.Context, jobs []models.TalentJob, forTalent bool) ([]models.TalentJob, error) {
	for i := range jobs {
		j := &jobs[i]
		id := j.TalentUserID
		if forTalent {
			id = j.CustomerID
		}
		u, err := s.users.ByID(ctx, id)
		if err != nil {
			return nil, err
		}
		j.Other = models.Contact{Name: u.PublicName()}
		if !forTalent {
			p, err := s.store.ByID(ctx, j.ProfileID)
			if err != nil {
				return nil, err
			}
			j.Other.Name = p.Name
		}
		if j.ContactShared() && u.IsActive {
			j.Other.Email, j.Other.Phone = u.Email, deref(u.Phone)
		}
	}
	return jobs, nil
}

func (s *Talent) CustomerJobs(ctx context.Context, customerID string) ([]models.TalentJob, error) {
	jobs, err := s.store.CustomerJobs(ctx, customerID)
	if err != nil {
		return nil, err
	}
	return s.withContacts(ctx, jobs, false)
}

func (s *Talent) TalentJobs(ctx context.Context, userID string) ([]models.TalentJob, error) {
	jobs, err := s.store.TalentJobs(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.withContacts(ctx, jobs, true)
}

// Cancel boleh dilakukan customer atau talent sebelum tanggal job (keputusan T3).
func (s *Talent) Cancel(ctx context.Context, userID, id string) error {
	j, err := s.store.Job(ctx, id)
	if err != nil {
		return err
	}
	other, link := j.TalentUserID, talentJobsLink
	switch userID {
	case j.CustomerID:
	case j.TalentUserID:
		other, link = j.CustomerID, customerJobs
	default:
		return repository.ErrNotFound
	}
	if j.Date <= s.today() {
		return ErrForbiddenStep
	}
	if err := s.store.SetJobStatus(ctx, id, []string{models.JobRequested, models.JobConfirmed}, models.JobCancelled, ""); err != nil {
		return err
	}
	s.notify(ctx, other, "Job dibatalkan", j.Title+" · "+j.Date, link)
	return nil
}

// Answer: talent menerima, menolak, atau menandai selesai job miliknya.
func (s *Talent) Answer(ctx context.Context, userID, id, status, reason string) error {
	j, err := s.store.Job(ctx, id)
	if err != nil {
		return err
	}
	if j.TalentUserID != userID {
		return repository.ErrNotFound
	}
	from, title := models.JobRequested, ""
	switch status {
	case models.JobConfirmed:
		title = "Job diterima talent"
		if j.Date < s.today() {
			return ErrForbiddenStep
		}
	case models.JobRejected:
		title = "Job ditolak talent"
	case models.JobCompleted:
		from, title = models.JobConfirmed, "Job ditandai selesai"
		if j.Date > s.today() {
			return ErrForbiddenStep
		}
	default:
		return InvalidError{"Status harus CONFIRMED, REJECTED, atau COMPLETED"}
	}
	reason = strings.TrimSpace(reason)
	if status != models.JobRejected {
		reason = ""
	} else if len(reason) > 500 || models.HasContact(reason) {
		return InvalidError{"Alasan maksimal 500 karakter dan tidak boleh berisi kontak"}
	}
	if err := s.store.SetJobStatus(ctx, id, []string{from}, status, reason); err != nil {
		return err
	}
	s.notify(ctx, j.CustomerID, title, j.Title+" · "+j.Date, customerJobs)
	return nil
}

// Contact membuka chat dengan talent yang tayang.
func (s *Talent) Contact(ctx context.Context, userID, slug string) (models.Conversation, error) {
	p, err := s.store.Published(ctx, slug)
	if err != nil {
		return models.Conversation{}, err
	}
	if p.UserID == userID {
		return models.Conversation{}, ErrOwnTalent
	}
	return s.inbox.OpenTalentConversation(ctx, models.Conversation{SpaceTitle: p.Name, SpaceSlug: p.Slug, CustomerID: userID, OwnerID: p.UserID, HostDisplayName: p.Name})
}
