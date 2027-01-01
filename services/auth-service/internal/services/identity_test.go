package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/security"
	"lockinspace/auth-service/internal/storage"
)

const (
	ownerID = "00000000-0000-4000-8000-0000000000b1"
	otherID = "00000000-0000-4000-8000-0000000000b2"
	coID    = "00000000-0000-4000-8000-0000000000b3"
	superID = "00000000-0000-4000-8000-0000000000b4"
)

// identityMem meniru repository.Users di memori untuk OTP, KYC, dan rekening.
type identityMem struct {
	IdentityStore
	users    map[string]models.User
	otps     []models.OTP
	attempts map[string]int
	kyc      []models.KYC
	accounts []models.BankAccount
	logs     []string // "tindakan admin ip"
}

func (m *identityMem) ByID(_ context.Context, id string) (models.User, error) {
	u, ok := m.users[id]
	if !ok {
		return u, repository.ErrNotFound
	}
	return u, nil
}

func (m *identityMem) CreateOTP(_ context.Context, o models.OTP) (string, error) {
	o.ID = strings.Repeat("x", len(m.otps)+1)
	m.otps = append(m.otps, o)
	return o.ID, nil
}

func (m *identityMem) DeleteOTP(context.Context, string) error {
	m.otps = m.otps[:len(m.otps)-1]
	return nil
}

func (m *identityMem) LatestOTP(_ context.Context, userID, channel string) (models.OTP, error) {
	for i := len(m.otps) - 1; i >= 0; i-- {
		if m.otps[i].UserID == userID && m.otps[i].Channel == channel {
			return m.otps[i], nil
		}
	}
	return models.OTP{}, repository.ErrNotFound
}

func (m *identityMem) AttemptOTP(_ context.Context, id string) (int, error) {
	m.attempts[id]++
	return m.attempts[id], nil
}

func (m *identityMem) ConfirmOTP(_ context.Context, o models.OTP) (models.User, error) {
	now := time.Now()
	for i := range m.otps {
		if m.otps[i].ID == o.ID {
			m.otps[i].VerifiedAt = &now
		}
	}
	u := m.users[o.UserID]
	if o.Channel == models.ChannelEmail {
		u.IsVerified = true
	} else {
		u.PhoneVerified = true
	}
	m.users[o.UserID] = u
	return u, nil
}

func (m *identityMem) CreateKYC(_ context.Context, k models.KYC, phone string, unchanged bool) (models.KYC, error) {
	u := m.users[k.UserID]
	u.RegisteredCountry, u.Phone, u.PhoneVerified = &k.Country, &phone, u.PhoneVerified && unchanged
	m.users[k.UserID] = u
	k.ID, k.Status = "k1", models.KYCPending
	m.kyc = append(m.kyc, k)
	return k, nil
}

func (m *identityMem) KYCByUser(_ context.Context, userID string) (list []models.KYC, _ error) {
	for _, k := range m.kyc {
		if k.UserID == userID {
			list = append(list, k)
		}
	}
	return list, nil
}

func (m *identityMem) KYC(context.Context, string) (models.KYC, error) { return m.kyc[0], nil }

func (m *identityMem) KYCQueue(context.Context, string) (list []models.KYCReview, _ error) {
	for _, k := range m.kyc {
		list = append(list, models.KYCReview{KYC: k, UserRole: m.users[k.UserID].Role})
	}
	return list, nil
}

func (m *identityMem) LogKTPAccess(_ context.Context, _, adminID, action, ip string) error {
	m.logs = append(m.logs, action+" "+adminID+" "+ip)
	return nil
}

func (m *identityMem) MarkKYCPurged(context.Context, string) error {
	now := time.Now()
	k := &m.kyc[0]
	k.FileDeletedAt, k.IDNumberEncrypted, k.IDDocumentURL, k.SelfieWithIDURL, k.Photo360URL = &now, "", "", "", nil
	return nil
}

func (m *identityMem) ReviewKYC(_ context.Context, _, by string, d models.KYCDecision) (models.KYC, error) {
	m.kyc[0].Status, m.kyc[0].ReviewedBy = d.Status, &by
	return m.kyc[0], nil
}

func (m *identityMem) Bank(_ context.Context, code string) (models.Bank, error) {
	country, ok := map[string]string{"BCA": "ID", "JAGO": "ID", "AU_CBA": "AU", "JP_MUFG": "JP"}[code]
	if !ok {
		return models.Bank{}, repository.ErrNotFound
	}
	return models.Bank{Code: code, Name: "Bank " + code, Country: country}, nil
}

func (m *identityMem) LinkBankAccount(_ context.Context, _ string, b models.BankAccount) (models.BankAccount, error) {
	m.accounts = append(m.accounts, b)
	return b, nil
}

type busMem struct {
	sent chan events.Event
	err  error
}

func (b *busMem) Publish(_ context.Context, eventType string, data any) error {
	if b.err != nil {
		return b.err
	}
	raw, err := json.Marshal(data)
	b.sent <- events.Event{Type: eventType, Data: raw}
	return err
}

func testKeys() security.Keys {
	return security.Keys{File: bytes.Repeat([]byte{7}, 32), Pepper: []byte("pepper-uji")}
}

func newIdentity(t *testing.T) (*Identity, *identityMem, *busMem) {
	t.Helper()
	phone, pending := "0812 3456 7890", models.KYCPending
	owner := user(ownerID, models.RoleCustomer, true)
	owner.Phone, owner.FullName = &phone, "Raka Pratama"
	co := user(coID, models.RoleCoAdmin, true)
	co.KYCStatus, co.Phone = &pending, &phone
	store := &identityMem{attempts: map[string]int{}, users: map[string]models.User{
		ownerID: owner, otherID: user(otherID, models.RoleCustomer, true), coID: co, superID: user(superID, models.RoleSuperadmin, true),
	}}
	bus := &busMem{sent: make(chan events.Event, 10)}
	files, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	return NewIdentity(IdentityConfig{Secret: "secret-uji", Files: files, Dev: true, Keys: testKeys()}, store, bus, mockOTP{dev: true}, DummyPaymentProvider{}), store, bus
}

func sentCode(t *testing.T, bus *busMem, wantType string) string {
	t.Helper()
	e := <-bus.sent
	require.Equal(t, wantType, e.Type)
	var o events.OTP
	require.NoError(t, json.Unmarshal(e.Data, &o))
	require.Regexp(t, `^[0-9]{6}$`, o.Code)
	return o.Code
}

func wrong(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func TestOTPMengaktifkanVerifikasi(t *testing.T) {
	for channel, event := range map[string]string{models.ChannelEmail: events.OTPEmail, models.ChannelWhatsApp: events.OTPWhatsApp} {
		t.Run(channel, func(t *testing.T) {
			s, store, bus := newIdentity(t)
			_, err := s.SendOTP(t.Context(), ownerID, channel)
			require.NoError(t, err)
			code := sentCode(t, bus, event)
			assert.NotContains(t, store.otps[0].CodeHash, code, "kode asli tidak disimpan")

			_, err = s.VerifyOTP(t.Context(), ownerID, channel, wrong(code))
			assert.ErrorIs(t, err, ErrOTPInvalid)
			_, err = s.VerifyOTP(t.Context(), otherID, channel, code)
			assert.ErrorIs(t, err, ErrOTPInvalid, "kode milik user lain")

			u, err := s.VerifyOTP(t.Context(), ownerID, channel, code)
			require.NoError(t, err)
			assert.Equal(t, channel == models.ChannelEmail, u.IsVerified)
			assert.Equal(t, channel == models.ChannelWhatsApp, u.PhoneVerified)
			_, err = s.VerifyOTP(t.Context(), ownerID, channel, code)
			assert.ErrorIs(t, err, ErrOTPExpired, "kode hanya sekali pakai")
			_, err = s.SendOTP(t.Context(), ownerID, channel)
			assert.ErrorIs(t, err, ErrAlreadyVerified)
		})
	}
}

func TestOTPDitolak(t *testing.T) {
	t.Run("kedaluwarsa", func(t *testing.T) {
		s, store, bus := newIdentity(t)
		_, err := s.SendOTP(t.Context(), ownerID, models.ChannelEmail)
		require.NoError(t, err)
		assert.WithinDuration(t, time.Now().Add(5*time.Minute), store.otps[0].ExpiresAt, 5*time.Second)
		store.otps[0].ExpiresAt = time.Now().Add(-time.Second)
		_, err = s.VerifyOTP(t.Context(), ownerID, models.ChannelEmail, sentCode(t, bus, events.OTPEmail))
		assert.ErrorIs(t, err, ErrOTPExpired)
		assert.False(t, store.users[ownerID].IsVerified)
	})
	t.Run("terkunci setelah lima kali salah", func(t *testing.T) {
		s, _, bus := newIdentity(t)
		_, err := s.SendOTP(t.Context(), ownerID, models.ChannelEmail)
		require.NoError(t, err)
		code := sentCode(t, bus, events.OTPEmail)
		for range otpMaxAttempts {
			_, err = s.VerifyOTP(t.Context(), ownerID, models.ChannelEmail, wrong(code))
			assert.ErrorIs(t, err, ErrOTPInvalid)
		}
		_, err = s.VerifyOTP(t.Context(), ownerID, models.ChannelEmail, code)
		assert.ErrorIs(t, err, ErrOTPLocked, "kode benar pun ditolak")
	})
	t.Run("telepon belum diisi", func(t *testing.T) {
		s, _, _ := newIdentity(t)
		_, err := s.SendOTP(t.Context(), otherID, models.ChannelWhatsApp)
		assert.ErrorIs(t, err, ErrPhoneMissing)
	})
	t.Run("WhatsApp di luar development", func(t *testing.T) {
		s, _, _ := newIdentity(t)
		s.cfg.Dev, s.otp = false, mockOTP{}
		_, err := s.SendOTP(t.Context(), ownerID, models.ChannelWhatsApp)
		assert.ErrorIs(t, err, ErrChannelInactive)
	})
	t.Run("RabbitMQ mati", func(t *testing.T) {
		s, store, bus := newIdentity(t)
		bus.err = errors.New("putus")
		_, err := s.SendOTP(t.Context(), ownerID, models.ChannelEmail)
		assert.ErrorIs(t, err, ErrDelivery)
		assert.Empty(t, store.otps, "user bisa langsung mencoba lagi")
	})
}

var pngFile = append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 100)...)

// kycPhotos mengupload lima foto dan mengembalikan pengajuan yang lengkap.
func kycPhotos(t *testing.T, s *Identity, userID string) models.KYCInput {
	t.Helper()
	var names []string
	for range 5 {
		n, err := s.SaveKYCFile(t.Context(), userID, "foto.png", bytes.NewReader(pngFile))
		require.NoError(t, err)
		names = append(names, n)
	}
	return models.KYCInput{Country: "ID", DocumentType: models.DocKTP, IDNumber: "3201010101900001",
		IDDocument: names[0], SelfieWithID: names[1], Photo360: names[2:]}
}

func TestKYCDitolakKalauTidakLengkap(t *testing.T) {
	s, store, _ := newIdentity(t)
	full := kycPhotos(t, s, ownerID)
	for name, change := range map[string]func(*models.KYCInput){
		"NIK 15 digit":            func(in *models.KYCInput) { in.IDNumber = "320101010190000" },
		"NIK 17 digit":            func(in *models.KYCInput) { in.IDNumber = "32010101019000011" },
		"NIK berisi huruf":        func(in *models.KYCInput) { in.IDNumber = "32010101019O0001" },
		"NIK angka non-Latin":     func(in *models.KYCInput) { in.IDNumber = strings.Repeat("٣", 16) },
		"dokumen negara lain":     func(in *models.KYCInput) { in.DocumentType = models.DocMyNumber },
		"tanpa foto dokumen":          func(in *models.KYCInput) { in.IDDocument = "" },
		"tanpa selfie":            func(in *models.KYCInput) { in.SelfieWithID = "" },
		"tanpa foto 360":          func(in *models.KYCInput) { in.Photo360 = nil },
		"foto 360 kurang satu":    func(in *models.KYCInput) { in.Photo360 = in.Photo360[:2] },
		"foto 360 ada yang kosong": func(in *models.KYCInput) { in.Photo360 = []string{in.Photo360[0], "", in.Photo360[2]} },
	} {
		t.Run(name, func(t *testing.T) {
			in := full
			change(&in)
			_, err := s.SubmitKYC(t.Context(), ownerID, in)
			var invalid InvalidError
			require.ErrorAs(t, err, &invalid)
			assert.Len(t, invalid, 1)
		})
	}
	for name, file := range map[string]string{
		"path lain":       "../../etc/passwd",
		"file tidak ada":  ownerID + "_" + strings.Repeat("a", 26) + ".png",
		"foto user lain":  kycPhotos(t, s, otherID).IDDocument,
	} {
		t.Run(name, func(t *testing.T) {
			in := full
			in.IDDocument = file
			_, err := s.SubmitKYC(t.Context(), ownerID, in)
			assert.ErrorIs(t, err, ErrKYCFile)
		})
	}
	assert.Empty(t, store.kyc)
}

func TestKYCDikirimLaluDiputuskan(t *testing.T) {
	s, store, bus := newIdentity(t)
	in := kycPhotos(t, s, ownerID)
	unused, err := s.SaveKYCFile(t.Context(), ownerID, "salah pilih.png", bytes.NewReader(pngFile))
	require.NoError(t, err)

	k, err := s.SubmitKYC(t.Context(), ownerID, in)
	require.NoError(t, err)
	assert.Equal(t, models.KYCPending, k.Status)
	assert.Equal(t, "••••••••••••0001", k.IDNumber, "pemiliknya pun hanya melihat empat digit terakhir")
	assert.Equal(t, "••••••••••••0001", store.kyc[0].IDNumber, "nomor lengkap tidak disimpan polos")
	assert.NotContains(t, store.kyc[0].IDNumberEncrypted, "3201010101900001")
	assert.Equal(t, testKeys().Hash("ID", models.DocKTP, "3201010101900001"), store.kyc[0].IDNumberHash)
	queue, err := s.KYCQueue(t.Context(), models.RoleSuperadmin, "")
	require.NoError(t, err)
	assert.Equal(t, "3201010101900001", queue[0].IDNumber, "admin melihat nomor lengkap selama diperiksa")
	assert.Equal(t, events.KYCSubmitted, (<-bus.sent).Type)
	assert.NoFileExists(t, filepath.Join(s.cfg.Files.(*storage.Local).Dir, unused), "foto yang tidak jadi dipakai dibuang")

	// Pemilik dan admin bisa membuka foto; orang lain dianggap tidak menemukannya.
	for id, want := range map[string]error{ownerID: nil, coID: nil, superID: nil, otherID: ErrKYCFile} {
		f, err := s.KYCFile(t.Context(), id, in.IDDocument, "10.0.0.1")
		assert.ErrorIs(t, err, want, id)
		if err == nil {
			assert.NoError(t, f.Close())
		}
	}
	assert.ElementsMatch(t, []string{"VIEW_KTP " + coID + " 10.0.0.1", "VIEW_KTP " + superID + " 10.0.0.1"}, store.logs, "hanya admin yang dicatat")
	name, f, err := s.AdminKYCFile(t.Context(), superID, "k1", "", "10.0.0.2")
	require.NoError(t, err)
	assert.Equal(t, in.IDDocument, name)
	require.NoError(t, f.Close())
	assert.Equal(t, "VIEW_KTP "+superID+" 10.0.0.2", store.logs[len(store.logs)-1])
	_, _, err = s.AdminKYCFile(t.Context(), superID, "k1", "ijazah", "")
	assert.ErrorIs(t, err, ErrKYCFile)
	locked := store.users[coID]
	locked.MustChangePassword = true
	store.users[coID] = locked
	_, err = s.KYCFile(t.Context(), coID, in.IDDocument, "")
	assert.ErrorIs(t, err, ErrKYCFile, "co_admin yang belum ganti password")
	_, err = s.KYCFile(t.Context(), superID, "../"+in.IDDocument, "")
	assert.ErrorIs(t, err, ErrKYCFile)

	var invalid InvalidError
	_, err = s.ReviewKYC(t.Context(), superID, "k1", models.KYCDecision{Status: models.KYCRejected})
	assert.ErrorAs(t, err, &invalid, "penolakan butuh alasan")
	_, err = s.ReviewKYC(t.Context(), superID, "k1", models.KYCDecision{Status: models.KYCPending})
	assert.ErrorAs(t, err, &invalid)
	s.cfg.PurgeVerified = true
	k, err = s.ReviewKYC(t.Context(), coID, "k1", models.KYCDecision{Status: models.KYCVerified, IP: "10.0.0.3"})
	require.NoError(t, err)
	assert.Equal(t, models.KYCVerified, k.Status)
	assert.Equal(t, events.KYCReviewed, (<-bus.sent).Type)

	assert.NotNil(t, k.FileDeletedAt)
	assert.NoFileExists(t, filepath.Join(s.cfg.Files.(*storage.Local).Dir, in.IDDocument))
	assert.NoFileExists(t, filepath.Join(s.cfg.Files.(*storage.Local).Dir, in.SelfieWithID))
	assert.Empty(t, store.kyc[0].IDNumberEncrypted)
	assert.NotEmpty(t, store.kyc[0].IDNumberHash, "hash tetap ada untuk cek nomor ganda")
	assert.Equal(t, "DELETE_FILE "+coID+" 10.0.0.3", store.logs[len(store.logs)-1])
	_, _, err = s.AdminKYCFile(t.Context(), superID, "k1", "", "")
	assert.ErrorIs(t, err, ErrKYCFileDeleted)
}

func TestKYCCoAdminDiputuskanSuperadmin(t *testing.T) {
	s, _, bus := newIdentity(t)
	_, err := s.SubmitKYC(t.Context(), coID, kycPhotos(t, s, coID))
	require.NoError(t, err)
	<-bus.sent

	list, err := s.KYCQueue(t.Context(), models.RoleCoAdmin, "")
	require.NoError(t, err)
	assert.Empty(t, list, "co_admin tidak melihat pengajuan admin")
	list, err = s.KYCQueue(t.Context(), models.RoleSuperadmin, "")
	require.NoError(t, err)
	assert.Len(t, list, 1)

	_, err = s.ReviewKYC(t.Context(), coID, "k1", models.KYCDecision{Status: models.KYCVerified})
	assert.ErrorIs(t, err, ErrNotAllowed, "tidak bisa menyetujui diri sendiri")
	_, err = s.ReviewKYC(t.Context(), superID, "k1", models.KYCDecision{Status: models.KYCVerified})
	assert.NoError(t, err)
}

// Negara dokumen, negara akun, dan awalan nomor telepon harus sama.
func TestKYCTerkunciKeNegaraAkun(t *testing.T) {
	id, jp := "ID", "JP"
	for name, tc := range map[string]struct {
		account        *string
		phone, country string
		doc, number    string
		wantPhone      string // kosong berarti ditolak
	}{
		"nomor +62 di akun Jepang":     {&jp, "+62 812 3456 7890", "JP", models.DocMyNumber, "123456789012", ""},
		"dokumen Jepang di akun ID":    {&id, "+62 812 3456 7890", "JP", models.DocMyNumber, "123456789012", ""},
		"nomor +81, dokumen Indonesia": {nil, "+81 90 1234 5678", "ID", models.DocKTP, "3201010101900001", ""},
		"akun baru dikunci ke Jepang":  {nil, "090-1234-5678", "JP", models.DocMyNumber, "123456789012", "+819012345678"},
		"nomor lokal Indonesia":        {&id, "0812 3456 7890", "ID", models.DocKTP, "3201010101900001", "+6281234567890"},
	} {
		t.Run(name, func(t *testing.T) {
			s, store, _ := newIdentity(t)
			u := store.users[ownerID]
			u.RegisteredCountry, u.PhoneVerified = tc.account, true
			store.users[ownerID] = u
			in := kycPhotos(t, s, ownerID)
			in.Country, in.DocumentType, in.IDNumber, in.Phone = tc.country, tc.doc, tc.number, tc.phone
			_, err := s.SubmitKYC(t.Context(), ownerID, in)
			if tc.wantPhone == "" {
				assert.ErrorAs(t, err, new(CountryError))
				assert.Empty(t, store.kyc)
				return
			}
			require.NoError(t, err)
			u = store.users[ownerID]
			assert.Equal(t, tc.country, *u.RegisteredCountry)
			assert.Equal(t, tc.wantPhone, *u.Phone)
			assert.Equal(t, tc.country == "ID", u.PhoneVerified, "hanya nomor yang sama tetap terverifikasi")
		})
	}
	t.Run("tanpa nomor telepon", func(t *testing.T) {
		s, _, _ := newIdentity(t)
		_, err := s.SubmitKYC(t.Context(), otherID, kycPhotos(t, s, otherID))
		assert.Equal(t, InvalidError{models.PhoneRequired}, err)
	})
}

func TestSuperadminBebasKYC(t *testing.T) {
	s, _, _ := newIdentity(t)
	_, err := s.SubmitKYC(t.Context(), superID, models.KYCInput{})
	assert.ErrorIs(t, err, ErrKYCNotRequired)
	_, err = s.SaveKYCFile(t.Context(), superID, "a.png", bytes.NewReader(pngFile))
	assert.ErrorIs(t, err, ErrKYCNotRequired)
}

func TestFileKYC(t *testing.T) {
	s, _, _ := newIdentity(t)
	_, err := s.SaveKYCFile(t.Context(), ownerID, "ktp.png", strings.NewReader("<html>bukan foto</html>"))
	assert.ErrorIs(t, err, ErrImageType)
	_, err = s.SaveKYCFile(t.Context(), ownerID, "ktp.png", bytes.NewReader(append(bytes.Clone(pngFile), make([]byte, MaxKYCBytes)...)))
	assert.ErrorIs(t, err, ErrImageSize)

	for range maxKYCFiles {
		_, err = s.SaveKYCFile(t.Context(), ownerID, "ktp.png", bytes.NewReader(pngFile))
		require.NoError(t, err)
	}
	_, err = s.SaveKYCFile(t.Context(), ownerID, "ktp.png", bytes.NewReader(pngFile))
	assert.ErrorIs(t, err, ErrKYCTooManyFiles)
	// Foto lama yang tidak pernah dikirim tidak menghabiskan jatah.
	files, _ := filepath.Glob(filepath.Join(s.cfg.Files.(*storage.Local).Dir, "*"))
	old := time.Now().Add(-2 * kycOrphanAge)
	require.NoError(t, os.Chtimes(files[0], old, old))
	_, err = s.SaveKYCFile(t.Context(), ownerID, "ktp.png", bytes.NewReader(pngFile))
	assert.NoError(t, err)
}

func TestRekeningTerhubungLewatProviderDummy(t *testing.T) {
	s, store, _ := newIdentity(t)
	b, err := s.LinkBankAccount(t.Context(), ownerID, "BCA", "123-456 7890")
	require.NoError(t, err)
	assert.True(t, b.IsVerified)
	assert.Equal(t, "RAKA PRATAMA", b.HolderName)
	assert.Equal(t, "••••••7890", b.AccountNumber)
	require.Len(t, store.accounts, 1)
	assert.True(t, store.accounts[0].IsVerified)
	assert.Equal(t, "1234567890", store.accounts[0].AccountNumber)
	assert.NotEmpty(t, store.accounts[0].ProviderRef)

	for name, tc := range map[string]struct{ bank, number string }{
		"panjang BCA salah": {"BCA", "12345678"},
		"terlalu pendek":    {"JAGO", "1234567"},
		"terlalu panjang":   {"JAGO", strings.Repeat("1", 17)},
		"berisi huruf":      {"JAGO", "12345678a"},
		"kosong":            {"JAGO", " "},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := s.LinkBankAccount(t.Context(), ownerID, tc.bank, tc.number)
			var invalid InvalidError
			assert.ErrorAs(t, err, &invalid)
		})
	}
	_, err = s.LinkBankAccount(t.Context(), ownerID, "ENTAH", "1234567890")
	assert.ErrorIs(t, err, ErrBankUnknown)
	assert.Len(t, store.accounts, 1, "yang ditolak tidak tersimpan")
}

func TestNomorWhatsApp(t *testing.T) {
	for in, want := range map[string]string{"0812 3456 7890": "6281234567890", "+62 812-3456-7890": "6281234567890", "+81 90 1234 5678": "819012345678"} {
		assert.Equal(t, want, phoneDigits(in))
	}
}

type adminsMem struct{ users map[string]models.User }

func (a adminsMem) ByID(_ context.Context, id string) (models.User, error) { return a.users[id], nil }
func (a adminsMem) ActiveAdmins(context.Context) (list []models.User, _ error) {
	for u := range maps.Values(a.users) {
		if models.IsAdmin(u.Role) {
			list = append(list, u)
		}
	}
	return list, nil
}

func TestNotifikasiKYC(t *testing.T) {
	_, store, _ := newIdentity(t)
	inbox := NewInbox(nil, adminsMem{store.users}, nil, nil, nil)
	notify := func(eventType string, k events.KYC) []models.Notification {
		raw, err := json.Marshal(k)
		require.NoError(t, err)
		list, err := inbox.notificationsFor(t.Context(), events.Event{Type: eventType, Data: raw})
		require.NoError(t, err)
		return list
	}
	assert.Len(t, notify(events.KYCSubmitted, events.KYC{UserID: ownerID, UserRole: models.RoleCustomer}), 2, "semua admin")
	list := notify(events.KYCSubmitted, events.KYC{UserID: coID, UserRole: models.RoleCoAdmin})
	require.Len(t, list, 1, "pengajuan co_admin hanya untuk superadmin")
	assert.Equal(t, superID, list[0].UserID)

	list = notify(events.KYCReviewed, events.KYC{UserID: ownerID, UserRole: models.RoleCustomer, Status: models.KYCRejected, Reason: "Foto buram"})
	assert.Equal(t, "Foto buram", list[0].Body)
	assert.Equal(t, "/owner/onboarding", list[0].LinkURL)
}

func TestKYCOtomatisLolos(t *testing.T) {
	s, _, bus := newIdentity(t)
	s.cfg.AutoVerify = true
	k, err := s.SubmitKYC(t.Context(), ownerID, kycPhotos(t, s, ownerID))
	require.NoError(t, err)
	assert.Equal(t, models.KYCVerified, k.Status)
	assert.Equal(t, events.KYCReviewed, (<-bus.sent).Type, "admin tidak diminta memeriksa")
}
