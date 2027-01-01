package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"uuid"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/events"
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
	Showcase(ctx context.Context) ([]models.ShowcaseItem, error)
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
	Fees(ctx context.Context) (map[string]int64, error)
	SetFee(ctx context.Context, adminID, currency string, amount int64) error
	BuyVerified(ctx context.Context, userID, currency string, amount int64) error
	SaveReview(ctx context.Context, jobID string, in models.ReviewInput) error
	AddCertificate(ctx context.Context, profileID, fileName string, in models.CertificateInput) error
	RemoveCertificate(ctx context.Context, profileID, id string) (string, error)
	CertificateFile(ctx context.Context, id string) (string, string, error)
	DecideCertificate(ctx context.Context, id, adminID string, from []string, to, reason string) (string, string, error)
	AllReviews(ctx context.Context) ([]models.ReviewRow, error)
	HideReview(ctx context.Context, jobID, adminID string, hidden bool, reason string) (string, error)
	DueReminders(ctx context.Context) ([]models.Reminder, error)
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
	private  storage.Provider // file sertifikat
	bus      Publisher        // email pengingat
	mediaURL string
	region   config.Region
	now      func() time.Time
}

func NewTalent(store TalentStore, users UserReader, inbox TalentInbox, files storage.Provider, publicAPIURL string, region config.Region) *Talent {
	return &Talent{store: store, users: users, inbox: inbox, files: files, mediaURL: strings.TrimRight(publicAPIURL, "/") + "/media/", region: region, now: time.Now}
}

// UseCertificateFiles memasang penyimpanan privat untuk file sertifikat.
func (s *Talent) UseCertificateFiles(files storage.Provider) { s.private = files }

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

func (s *Talent) Showcase(ctx context.Context) ([]models.ShowcaseItem, error) {
	return s.store.Showcase(ctx)
}

func (s *Talent) Public(ctx context.Context, slug string) (models.TalentDetail, error) {
	p, err := s.store.Published(ctx, slug)
	if err != nil {
		return models.TalentDetail{}, err
	}
	d, err := s.store.Detail(ctx, p)
	// Publik hanya melihat sertifikasi yang disetujui.
	d.Certificates = slices.DeleteFunc(d.Certificates, func(c models.Certificate) bool { return c.Status != models.CertificateApproved })
	return d, err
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
	if err := s.store.SetStatus(ctx, d.ID, []string{models.TalentDraft, models.TalentRejected}, models.TalentPending, ""); err != nil {
		return err
	}
	s.notifyAdmins(ctx, d.Name)
	return nil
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

// notifyAdmins mengabari bahwa ada profil atau sertifikasi yang menunggu keputusan.
func (s *Talent) notifyAdmins(ctx context.Context, name string) {
	admins, err := s.users.ActiveAdmins(ctx)
	if err != nil {
		slog.Error("admin tidak bisa dikabari", "err", err)
	}
	for _, a := range admins {
		s.notify(ctx, a.ID, "Talent menunggu persetujuan", name, "/admin/talents")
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
		j.CanReview = !forTalent && s.reviewable(*j)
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

// Fees mengembalikan tarif verified setahun untuk semua mata uang.
func (s *Talent) Fees(ctx context.Context) ([]models.TalentFee, error) {
	set, err := s.store.Fees(ctx)
	if err != nil {
		return nil, err
	}
	fees := slices.Clone(models.TalentFees)
	for i := range fees {
		if amount, ok := set[fees[i].Currency]; ok {
			fees[i].Amount = amount
		}
	}
	return fees, nil
}

func (s *Talent) SetFee(ctx context.Context, adminID, currency string, amount int64) error {
	i := slices.IndexFunc(models.TalentFees, func(f models.TalentFee) bool { return f.Currency == currency })
	if i < 0 {
		return InvalidError{"Mata uang tidak dikenal"}
	}
	if f := models.TalentFees[i]; amount < f.Min || amount > f.Max {
		return InvalidError{fmt.Sprintf("Tarif %s harus %d sampai %d", currency, f.Min, f.Max)}
	}
	return s.store.SetFee(ctx, adminID, currency, amount)
}

// Fee adalah tarif yang berlaku untuk akun ini.
func (s *Talent) Fee(ctx context.Context, userID string) (models.TalentFee, error) {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return models.TalentFee{}, err
	}
	fees, err := s.Fees(ctx)
	if err != nil {
		return models.TalentFee{}, err
	}
	currency := s.currency(u)
	i := slices.IndexFunc(fees, func(f models.TalentFee) bool { return f.Currency == currency })
	if i < 0 {
		return models.TalentFee{}, repository.ErrNotFound
	}
	return fees[i], nil
}

// BuyVerified membayar verified setahun dari saldo. seen adalah tarif yang ditampilkan ke talent: kalau admin sudah
// mengubahnya, saldo tidak dipotong.
func (s *Talent) BuyVerified(ctx context.Context, userID string, seen int64) error {
	fee, err := s.Fee(ctx, userID)
	if err != nil {
		return err
	}
	if fee.Amount != seen {
		return repository.ErrFeeChanged
	}
	return s.store.BuyVerified(ctx, userID, fee.Currency, fee.Amount)
}

// reviewable: job sudah selesai, atau sudah diterima dan tanggalnya lewat. Talent tidak bisa menghindari ulasan
// hanya dengan tidak menandai selesai.
func (s *Talent) reviewable(j models.TalentJob) bool {
	return j.Status == models.JobCompleted || j.Status == models.JobConfirmed && j.Date < s.today()
}

// Review menyimpan ulasan customer yang sudah memakai jasa talent. Ulasan berikutnya mengganti yang lama.
func (s *Talent) Review(ctx context.Context, customerID, jobID string, in models.ReviewInput) error {
	if errs := in.Normalize(); len(errs) > 0 {
		return InvalidError(errs)
	}
	j, err := s.store.Job(ctx, jobID)
	if err != nil {
		return err
	}
	if j.CustomerID != customerID {
		return repository.ErrNotFound
	}
	if !s.reviewable(j) {
		return ErrForbiddenStep
	}
	if err := s.store.SaveReview(ctx, jobID, in); err != nil {
		return err
	}
	s.notify(ctx, j.TalentUserID, "Ada ulasan baru", j.Title, talentLink)
	return nil
}

// Awalan "cert-" membedakannya dari foto KYC (diawali ID akun), yang dibersihkan kalau tidak dipakai pengajuan KYC.
func certificatePrefix(userID string) string { return "cert-" + userID + "-" }

// AddCertificate menyimpan file di penyimpanan privat dan menunggu keputusan admin.
func (s *Talent) AddCertificate(ctx context.Context, userID, fileName string, r io.Reader, in models.CertificateInput) error {
	if errs := in.Normalize(); len(errs) > 0 {
		return InvalidError(errs)
	}
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return err
	}
	name, err := saveImage(ctx, s.private, certificatePrefix(userID), fileName, r, MaxAvatarBytes)
	if err != nil {
		return err
	}
	if err := s.store.AddCertificate(ctx, p.ID, name, in); err != nil {
		s.deletePrivate(ctx, name)
		return err
	}
	s.notifyAdmins(ctx, p.Name)
	return nil
}

func (s *Talent) deletePrivate(ctx context.Context, name string) {
	if name == "" {
		return
	}
	if err := s.private.Delete(ctx, name); err != nil && !errors.Is(err, storage.ErrNotFound) {
		slog.Warn("file sertifikat belum terhapus", "file", name, "err", err)
	}
}

func (s *Talent) RemoveCertificate(ctx context.Context, userID, id string) error {
	p, err := s.store.ByUser(ctx, userID)
	if err != nil {
		return err
	}
	name, err := s.store.RemoveCertificate(ctx, p.ID, id)
	if err == nil {
		s.deletePrivate(ctx, name)
	}
	return err
}

// CertificateFile hanya untuk pemiliknya dan admin. Orang lain mendapat "tidak ditemukan".
func (s *Talent) CertificateFile(ctx context.Context, userID, role, id string) (storage.File, string, error) {
	name, owner, err := s.store.CertificateFile(ctx, id)
	if err != nil {
		return storage.File{}, "", err
	}
	if owner != userID && !models.IsAdmin(role) || name == "" {
		return storage.File{}, "", repository.ErrNotFound
	}
	file, err := s.private.Open(ctx, name)
	if errors.Is(err, storage.ErrNotFound) {
		err = repository.ErrNotFound
	}
	return file, name, err
}

// DecideCertificate: admin menyetujui atau menolak. Persetujuan bisa dicabut dengan menolaknya.
func (s *Talent) DecideCertificate(ctx context.Context, adminID, id, status, reason string) error {
	reason = strings.TrimSpace(reason)
	from := map[string][]string{
		models.CertificateApproved: {models.CertificatePending},
		models.CertificateRejected: {models.CertificatePending, models.CertificateApproved},
	}[status]
	if from == nil {
		return InvalidError{"Status harus APPROVED atau REJECTED"}
	}
	if status == models.CertificateApproved {
		reason = ""
	} else if reason == "" || len(reason) > 500 {
		return InvalidError{"Alasan wajib diisi, maksimal 500 karakter"}
	}
	owner, title, err := s.store.DecideCertificate(ctx, id, adminID, from, status, reason)
	if err != nil {
		return err
	}
	message := "Sertifikasi disetujui"
	if status == models.CertificateRejected {
		message = "Sertifikasi ditolak"
	}
	s.notify(ctx, owner, message, title, talentLink)
	return nil
}

func (s *Talent) AllReviews(ctx context.Context) ([]models.ReviewRow, error) {
	return s.store.AllReviews(ctx)
}

// ModerateReview menyembunyikan ulasan (dengan alasan) atau menampilkannya lagi. Penulisnya dikabari saat disembunyikan.
func (s *Talent) ModerateReview(ctx context.Context, adminID, jobID, status, reason string) error {
	reason = strings.TrimSpace(reason)
	switch {
	case status != "HIDDEN" && status != "VISIBLE":
		return InvalidError{"Status harus HIDDEN atau VISIBLE"}
	case status == "VISIBLE":
		reason = ""
	case reason == "" || len(reason) > 500:
		return InvalidError{"Alasan wajib diisi, maksimal 500 karakter"}
	}
	author, err := s.store.HideReview(ctx, jobID, adminID, status == "HIDDEN", reason)
	if err != nil {
		return err
	}
	if status == "HIDDEN" {
		s.notify(ctx, author, "Ulasanmu disembunyikan admin", shorten(reason), customerJobs)
	}
	return nil
}

// UseBus memasang pengirim email untuk pengingat.
func (s *Talent) UseBus(bus Publisher) { s.bus = bus }

// Remind mengabari talent yang badge verified-nya akan atau sudah habis, lewat notifikasi dan email.
func (s *Talent) Remind(ctx context.Context) error {
	due, err := s.store.DueReminders(ctx)
	if err != nil {
		return err
	}
	for _, r := range due {
		title := "Badge verified akan habis"
		if r.Stage == 3 {
			title = "Badge verified sudah habis"
		}
		date := r.Until.Format("02-01-2006")
		s.notify(ctx, r.UserID, title, date, talentLink)
		if s.bus == nil {
			continue
		}
		if err := s.bus.Publish(ctx, events.NotificationSend, events.Notification{UserID: r.UserID, Subject: title,
			Body: "Masa badge verified talent kamu sampai " + date + ".\n\nPerpanjang dari Dashboard talent di LockinSpace, dibayar dari saldo."}); err != nil {
			slog.Error("email pengingat badge gagal dikirim", "user_id", r.UserID, "err", err)
		}
	}
	return nil
}

// RunReminders memeriksa pengingat sekarang lalu berkala sampai ctx selesai.
func (s *Talent) RunReminders(ctx context.Context, every time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		if err := s.Remind(ctx); err != nil && ctx.Err() == nil {
			slog.Error("pengingat badge verified gagal", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
