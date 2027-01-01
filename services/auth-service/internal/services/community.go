package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
	"uuid"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/storage"
)

// CommunityStore menyimpan data komunitas. Implementasinya repository.Community.
type CommunityStore interface {
	List(ctx context.Context, f models.CommunityFilter) (models.CommunityPage, error)
	Published(ctx context.Context, slug string) (models.Community, error)
	Reference(ctx context.Context, id, userID string) (models.CommunityRef, error)
	Create(ctx context.Context, userID, slug string, in models.CommunityInput) (string, error)
	Mine(ctx context.Context, userID string) ([]models.MyCommunity, error)
	Member(ctx context.Context, id, userID string) (models.MyCommunity, error)
	Members(ctx context.Context, id string) ([]models.CommunityMember, error)
	Update(ctx context.Context, id string, from []string, in models.CommunityInput) error
	SetCover(ctx context.Context, id string, from []string, url string) (string, error)
	Join(ctx context.Context, code, userID string) (string, bool, error)
	RemoveMember(ctx context.Context, id, memberID, onlyUser string) error
	CountInvite(ctx context.Context, id string) (bool, error)
	ByEmail(ctx context.Context, email string) (string, string, error)
	LeaderID(ctx context.Context, id string) (string, error)
	Submit(ctx context.Context, id string, from []string, min int) (bool, error)
	AdminList(ctx context.Context, status string) ([]models.AdminCommunity, error)
	Decide(ctx context.Context, id, adminID string, from []string, to, reason string) (string, string, error)
}

type CommunityMailer interface {
	SendNotification(to, name, subject, body string) error
}

var (
	ErrNotLeader         = errors.New("hanya leader yang bisa melakukan ini")
	ErrCommunityLocked   = errors.New("komunitas sedang ditinjau atau sudah tayang")
	ErrCommunityTooSmall = errors.New("anggota komunitas kurang")
	ErrInviteLimit       = errors.New("jatah undangan hari ini habis")

	communityImageRe = regexp.MustCompile(`^community-[a-z0-9-]+\.(jpg|png|webp)$`)
	// Komunitas hanya bisa diubah sebelum diajukan atau sesudah ditolak.
	communityEditable = []string{models.CommunityDraft, models.CommunityRejected}
)

const communityLink = "/community/create"

type Community struct {
	store    CommunityStore
	users    UserReader
	inbox    TalentInbox
	files    storage.Provider
	mail     CommunityMailer
	mediaURL string
	appURL   string
}

func NewCommunity(store CommunityStore, users UserReader, inbox TalentInbox, files storage.Provider, mailer CommunityMailer, publicAPIURL, publicAppURL string) *Community {
	return &Community{store, users, inbox, files, mailer, strings.TrimRight(publicAPIURL, "/") + "/media/", strings.TrimRight(publicAppURL, "/")}
}

func (s *Community) Directory(ctx context.Context, f models.CommunityFilter) (models.CommunityPage, error) {
	f.Query = strings.TrimSpace(f.Query)
	if utf8.RuneCountInString(f.Query) > 80 {
		f.Query = string([]rune(f.Query)[:80])
	}
	return s.store.List(ctx, f)
}

func (s *Community) Public(ctx context.Context, slug string) (models.Community, error) {
	return s.store.Published(ctx, slug)
}

func (s *Community) Reference(ctx context.Context, id, userID string) (models.CommunityRef, error) {
	return s.store.Reference(ctx, id, userID)
}

// customer memastikan pelakunya akun customer aktif (space owner termasuk).
func (s *Community) customer(ctx context.Context, userID string) (models.User, error) {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return u, err
	}
	if u.Role != models.RoleCustomer {
		return u, ErrNotCustomer
	}
	return u, nil
}

func (s *Community) Create(ctx context.Context, userID string, in models.CommunityInput) (models.MyCommunity, error) {
	if _, err := s.customer(ctx, userID); err != nil {
		return models.MyCommunity{}, err
	}
	if errs := in.Normalize(); len(errs) > 0 {
		return models.MyCommunity{}, InvalidError(errs)
	}
	id, err := s.store.Create(ctx, userID, slugFor(in.Name), in)
	if err != nil {
		return models.MyCommunity{}, err
	}
	return s.Manage(ctx, userID, id)
}

func (s *Community) Mine(ctx context.Context, userID string) ([]models.MyCommunity, error) {
	return s.store.Mine(ctx, userID)
}

// Manage mengembalikan satu komunitas untuk anggotanya; daftar nama anggota hanya untuk leader.
func (s *Community) Manage(ctx context.Context, userID, id string) (models.MyCommunity, error) {
	c, err := s.store.Member(ctx, id, userID)
	if err != nil || c.Role != models.CommunityLeader {
		return c, err
	}
	c.Members, err = s.store.Members(ctx, id)
	return c, err
}

func (s *Community) leader(ctx context.Context, userID, id string) (models.MyCommunity, error) {
	c, err := s.store.Member(ctx, id, userID)
	if err == nil && c.Role != models.CommunityLeader {
		err = ErrNotLeader
	}
	return c, err
}

func (s *Community) editable(ctx context.Context, userID, id string) (models.MyCommunity, error) {
	c, err := s.leader(ctx, userID, id)
	if err == nil && c.Status != models.CommunityDraft && c.Status != models.CommunityRejected {
		err = ErrCommunityLocked
	}
	return c, err
}

func (s *Community) Update(ctx context.Context, userID, id string, in models.CommunityInput) error {
	if _, err := s.editable(ctx, userID, id); err != nil {
		return err
	}
	if errs := in.Normalize(); len(errs) > 0 {
		return InvalidError(errs)
	}
	return s.store.Update(ctx, id, communityEditable, in)
}

func (s *Community) SetCover(ctx context.Context, userID, id, fileName string, r io.Reader) error {
	if _, err := s.editable(ctx, userID, id); err != nil {
		return err
	}
	name, err := saveImage(ctx, s.files, "community-", fileName, r, MaxAvatarBytes)
	if err != nil {
		return err
	}
	old, err := s.store.SetCover(ctx, id, communityEditable, s.mediaURL+name)
	if err != nil {
		s.deleteCover(ctx, s.mediaURL+name)
		return err
	}
	s.deleteCover(ctx, old)
	return nil
}

func (s *Community) deleteCover(ctx context.Context, url string) {
	if name := path.Base(url); strings.HasPrefix(url, s.mediaURL) && communityImageRe.MatchString(name) {
		if err := s.files.Delete(ctx, name); err != nil && !errors.Is(err, storage.ErrNotFound) {
			slog.Warn("cover komunitas lama belum terhapus", "file", name, "err", err)
		}
	}
}

// Invite mengirim link undangan ke email customer terdaftar. Orangnya bergabung sendiri lewat link itu.
// Jawabannya sama untuk email yang terdaftar maupun tidak, supaya daftar akun tidak bisa ditebak.
func (s *Community) Invite(ctx context.Context, userID, id, email string) error {
	c, err := s.leader(ctx, userID, id)
	if err != nil {
		return err
	}
	email = strings.TrimSpace(email)
	if !strings.Contains(email, "@") || len(email) > 254 {
		return InvalidError{"Email tidak valid"}
	}
	ok, err := s.store.CountInvite(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInviteLimit
	}
	name, address, err := s.store.ByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	inviter, err := s.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	body := fmt.Sprintf("%s mengundang Anda bergabung ke komunitas %q di LockinSpace.\n\nBuka link berikut untuk bergabung:\n%s/community/join?code=%s\n\nAbaikan email ini kalau Anda tidak mengenal pengirimnya.",
		inviter.FullName, c.Name, s.appURL, c.InviteCode)
	// Dikirim di belakang supaya lama jawabannya tidak membedakan email yang terdaftar.
	go func() {
		if err := s.mail.SendNotification(address, name, "Undangan komunitas "+c.Name, body); err != nil {
			slog.Error("email undangan komunitas gagal dikirim", "err", err)
		}
	}()
	return nil
}

func (s *Community) Join(ctx context.Context, userID, code string) (models.MyCommunity, error) {
	u, err := s.customer(ctx, userID)
	if err != nil {
		return models.MyCommunity{}, err
	}
	id, joined, err := s.store.Join(ctx, strings.TrimSpace(code), userID)
	if err != nil {
		return models.MyCommunity{}, err
	}
	c, err := s.store.Member(ctx, id, userID)
	if err != nil {
		return c, err
	}
	if joined {
		leader, err := s.store.LeaderID(ctx, id)
		if err == nil {
			err = s.inbox.SaveNotifications(ctx, uuid.NewV4().String(), []models.Notification{{UserID: leader, Type: "community", Title: "Anggota baru di " + c.Name, Body: u.FullName, LinkURL: communityLink}})
		}
		if err != nil {
			slog.Error("notifikasi komunitas gagal disimpan", "err", err)
		}
	}
	return c, nil
}

// RemoveMember: leader mengeluarkan anggota, atau anggota keluar sendiri.
func (s *Community) RemoveMember(ctx context.Context, userID, id, memberID string) error {
	c, err := s.store.Member(ctx, id, userID)
	if err != nil {
		return err
	}
	only := userID
	if c.Role == models.CommunityLeader {
		only = ""
	}
	return s.store.RemoveMember(ctx, id, memberID, only)
}

func (s *Community) Submit(ctx context.Context, userID, id string) error {
	c, err := s.editable(ctx, userID, id)
	if err != nil {
		return err
	}
	if c.MemberCount < models.MinCommunityMembers {
		return ErrCommunityTooSmall
	}
	ok, err := s.store.Submit(ctx, id, communityEditable, models.MinCommunityMembers)
	if err == nil && !ok {
		err = ErrCommunityTooSmall
	}
	return err
}

func (s *Community) AdminList(ctx context.Context, status string) ([]models.AdminCommunity, error) {
	return s.store.AdminList(ctx, status)
}

func (s *Community) Approve(ctx context.Context, adminID, id string) error {
	return s.decide(ctx, adminID, id, []string{models.CommunityPending}, models.CommunityApproved, "")
}

// Reject juga dipakai untuk menurunkan komunitas yang sudah tayang.
func (s *Community) Reject(ctx context.Context, adminID, id, reason string) error {
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n < 3 || n > 500 {
		return InvalidError{"Alasan penolakan 3 sampai 500 karakter"}
	}
	return s.decide(ctx, adminID, id, []string{models.CommunityPending, models.CommunityApproved}, models.CommunityRejected, reason)
}

func (s *Community) decide(ctx context.Context, adminID, id string, from []string, to, reason string) error {
	leader, name, err := s.store.Decide(ctx, id, adminID, from, to, reason)
	if err != nil {
		return err
	}
	title := "Komunitas " + name + " disetujui"
	if to == models.CommunityRejected {
		title = "Komunitas " + name + " ditolak"
	}
	err = s.inbox.SaveNotifications(ctx, uuid.NewV4().String(), []models.Notification{{UserID: leader, Type: "community", Title: title, Body: shorten(reason), LinkURL: communityLink}})
	if err != nil {
		slog.Error("notifikasi komunitas gagal disimpan", "err", err)
	}
	return nil
}

// SeedCommunities mengisi komunitas contoh memakai akun simulasi, supaya /community tidak kosong.
func SeedCommunities(ctx context.Context, store interface {
	SeedSample(ctx context.Context, slug string, in models.CommunityInput, status string, emails []string) error
}) error {
	const one, two = "customer1@lockinspace.test", "customer2@lockinspace.test"
	samples := []struct {
		name, city, category, status string
		description                  string
		emails                       []string
	}{
		{"Contoh Lensa Pagi", "Jakarta", "photography", models.CommunityApproved, "Komunitas contoh. Memotret jalanan setiap Minggu pagi, lalu membahas hasilnya bersama di studio.", []string{one, two}},
		{"Contoh Jam Sore Bandung", "Bandung", "music", models.CommunityApproved, "Komunitas contoh. Latihan dan jam session terbuka untuk pemain band pemula maupun lama.", []string{two, one}},
		{"Contoh Suara Kota Podcast", "Jakarta", "podcast", models.CommunityPending, "Komunitas contoh. Belajar merekam dan menyunting podcast bersama, satu episode per bulan.", []string{one, two}},
	}
	for _, s := range samples {
		in := models.CommunityInput{Name: s.name, Description: s.description, City: s.city, Category: s.category, Platform: "other"}
		if err := store.SeedSample(ctx, slugFor(s.name), in, s.status, s.emails); err != nil {
			return err
		}
	}
	return nil
}
