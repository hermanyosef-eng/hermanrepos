package services

import (
	"context"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

var (
	ErrWrongPassword = errors.New("password saat ini salah")
	ErrOwnAccount    = errors.New("tidak bisa dilakukan pada akun sendiri")
	ErrSamePassword  = errors.New("password baru sama dengan yang lama")
	ErrNotAllowed    = errors.New("admin tidak berhak mengelola akun ini")
	ErrNameLocked    = errors.New("nama asli terkunci setelah identitas terverifikasi")
	ErrUsernameFixed = errors.New("username superadmin permanen")
	ErrSuperadmin    = errors.New("akun superadmin tidak bisa dinonaktifkan atau diganti rolenya")
	ErrInviteOnly    = errors.New("co_admin hanya bisa dibuat lewat undangan")
)

// ListUsers: role kosong berarti semua role.
func (a *Auth) ListUsers(ctx context.Context, search, role string) ([]models.UserView, error) {
	users, err := a.users.List(ctx, search, role)
	if err != nil {
		return nil, err
	}
	out := make([]models.UserView, len(users))
	for i, u := range users {
		out[i] = u.View()
	}
	return out, nil
}

// UpdateUser menyimpan perubahan data user. Email baru harus dikonfirmasi ulang, jadi link verifikasi langsung dikirim.
// own berarti user mengubah akunnya sendiri: nama aslinya terkunci setelah identitasnya terverifikasi.
func (a *Auth) UpdateUser(ctx context.Context, id string, in models.AdminUserInput, own bool) (u models.User, emailChanged bool, err error) {
	before, err := a.users.ByID(ctx, id)
	if err != nil {
		return before, false, err
	}
	if err := lockProfile(before, &in.ProfileInput); err != nil {
		return before, false, err
	}
	if own && in.Name != nil && *in.Name != before.FullName && deref(before.KYCStatus) == models.KYCVerified {
		return before, false, ErrNameLocked
	}
	u, err = a.users.Update(ctx, id, in)
	if err != nil {
		return u, false, err
	}
	if emailChanged = u.Email != before.Email; emailChanged {
		err = a.sendVerification(u)
	}
	return u, emailChanged, err
}

// managed memuat user yang akan dikelola setelah memastikan admin ini berhak. Role admin dibaca ulang dari
// database, bukan dari JWT, supaya admin yang baru dinonaktifkan langsung kehilangan haknya.
func (a *Auth) managed(ctx context.Context, adminID, id string) (models.User, error) {
	admin, err := a.users.ByID(ctx, adminID)
	if errors.Is(err, repository.ErrNotFound) {
		return admin, ErrNotAllowed
	}
	if err != nil {
		return admin, err
	}
	target, err := a.users.ByID(ctx, id)
	if err == nil && !admin.CanManage(target) {
		err = ErrNotAllowed
	}
	return target, err
}

// AdminUpdateUser menolak perubahan role sendiri (supaya selalu ada admin yang tersisa) dan
// kenaikan menjadi admin (co_admin hanya lewat undangan).
func (a *Auth) AdminUpdateUser(ctx context.Context, adminID, id string, in models.AdminUserInput) (models.User, bool, error) {
	target, err := a.managed(ctx, adminID, id)
	if err != nil {
		return target, false, err
	}
	if in.Role != nil && *in.Role != target.Role {
		if id == adminID {
			return target, false, ErrOwnAccount
		}
		if target.Role == models.RoleSuperadmin {
			return target, false, ErrSuperadmin
		}
		if models.IsAdmin(*in.Role) {
			return target, false, ErrInviteOnly
		}
	}
	// Superadmin adalah jalan masuk darurat, jadi username-nya tidak boleh berubah. Yang masih kosong boleh diisi sekali.
	if name := deref(target.Username); target.Role == models.RoleSuperadmin && name != "" && in.Username != nil && *in.Username != name {
		return target, false, ErrUsernameFixed
	}
	return a.UpdateUser(ctx, id, in, id == adminID)
}

// SetUserStatus mengaktifkan atau menonaktifkan akun, sekaligus menyembunyikan atau menampilkan space miliknya.
func (a *Auth) SetUserStatus(ctx context.Context, adminID, id string, active bool) (models.User, error) {
	target, err := a.managed(ctx, adminID, id)
	if err != nil {
		return target, err
	}
	if id == adminID {
		return models.User{}, ErrOwnAccount
	}
	// Superadmin adalah jalan masuk darurat, jadi tidak bisa dinonaktifkan siapa pun. Mengaktifkan kembali tetap boleh.
	if target.Role == models.RoleSuperadmin && !active {
		return models.User{}, ErrSuperadmin
	}
	return a.users.SetActive(ctx, id, active, func() error { return a.syncStatus(ctx, id, active) })
}

// IDsByEmail memetakan email ke ID akun.
func (a *Auth) IDsByEmail(ctx context.Context, emails []string) (map[string]string, error) {
	return a.users.IDsByEmail(ctx, emails)
}

func (a *Auth) Lookup(ctx context.Context, ids []string) ([]models.UserSummary, error) {
	return a.users.Lookup(ctx, ids)
}

// CheckAccess memastikan access token belum dicabut dan masih sesuai dengan akunnya: masih aktif, role belum berubah,
// mode space owner belum dicabut, dan password belum diganti sejak token terbit. JWT sendiri tidak tahu perubahan ini sampai kedaluwarsa.
// gate berisi alasan area admin masih tertutup untuk akun ini.
func (a *Auth) CheckAccess(ctx context.Context, token string) (gate string, err error) {
	u, cl, err := a.userFromToken(ctx, token, typeAccess)
	if err != nil {
		return "", err
	}
	if cl.Role != u.Role || (cl.IsSpaceowner && !u.IsSpaceowner) || issuedBeforePasswordChange(cl, u) {
		return "", ErrInvalidToken
	}
	return u.AdminGate(time.Now()), nil
}

// AdminGate mengembalikan kode alasan admin ini belum boleh memakai area admin, atau kosong.
func (a *Auth) AdminGate(ctx context.Context, id string) (string, error) {
	u, err := a.users.ByID(ctx, id)
	return u.AdminGate(time.Now()), err
}

// ChangePassword mengembalikan sesi baru, karena refresh token yang lama langsung tidak berlaku.
func (a *Auth) ChangePassword(ctx context.Context, id, current, next string) (Session, error) {
	u, err := a.users.ByID(ctx, id)
	if err != nil {
		return Session{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(current)) != nil {
		return Session{}, ErrWrongPassword
	}
	if current == next {
		return Session{}, ErrSamePassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return Session{}, err
	}
	if err := a.users.SetPassword(ctx, id, string(hash)); err != nil {
		return Session{}, err
	}
	return a.session(ctx, u)
}
