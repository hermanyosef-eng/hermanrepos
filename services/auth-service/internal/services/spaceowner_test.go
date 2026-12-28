package services

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/storage"
)

func TestBecomeSpaceowner(t *testing.T) {
	phone, city, indonesia, japan := "0812 3456 7890", "Bandung", "ID", "JP"
	full := models.SpaceownerInput{OwnerDisplayName: "Studio Raka", Location: city, Phone: "+6281234567890", PhoneUnchanged: true}

	pending := models.KYCPending
	ready := user("u1", models.RoleCustomer, true)
	ready.Phone, ready.IsVerified, ready.PhoneVerified, ready.KYCStatus = &phone, true, true, &pending
	ready.RegisteredCountry, ready.KYCCountry = &indonesia, &indonesia

	t.Run("customer naik tanpa kehilangan role customer", func(t *testing.T) {
		a, store, _ := newAuth(t, config.Config{})
		after := ready
		after.IsSpaceowner = true
		store.On("ByID", "u1").Return(ready, nil).Once()
		store.On("BecomeSpaceowner", "u1", full).Return(after, nil)

		s, err := a.BecomeSpaceowner(t.Context(), "u1", models.SpaceownerInput{OwnerDisplayName: "  Studio Raka ", Location: city, Phone: phone})
		require.NoError(t, err)
		assert.True(t, s.User.IsSpaceowner)

		store.On("ByID", "u1").Return(after, nil)
		_, cl, err := a.userFromToken(t.Context(), s.AccessToken, typeAccess)
		require.NoError(t, err)
		assert.True(t, cl.IsSpaceowner)
		assert.Equal(t, models.RoleCustomer, cl.Role, "booking-service hanya menerima role customer untuk booking")
		assert.NoError(t, access(a, s.AccessToken))
	})

	saved := ready
	saved.Location = &city
	t.Run("lokasi dan telepon yang sudah ada tidak perlu diisi lagi", func(t *testing.T) {
		a, store, _ := newAuth(t, config.Config{})
		in := models.SpaceownerInput{OwnerDisplayName: "Studio Raka"}
		store.On("ByID", "u1").Return(saved, nil)
		store.On("BecomeSpaceowner", "u1", models.SpaceownerInput{OwnerDisplayName: "Studio Raka", Phone: "+6281234567890", PhoneUnchanged: true}).Return(saved, nil)
		_, err := a.BecomeSpaceowner(t.Context(), "u1", in)
		assert.NoError(t, err)
	})
	for name, tc := range map[string]struct {
		user models.User
		in   models.SpaceownerInput
		want int
	}{
		"nama host kosong":           {saved, models.SpaceownerInput{OwnerDisplayName: " "}, 1},
		"nama host terlalu panjang":  {saved, models.SpaceownerInput{OwnerDisplayName: strings.Repeat("a", 101)}, 1},
		"lokasi dan telepon belum ada": {user("u1", models.RoleCustomer, true), models.SpaceownerInput{OwnerDisplayName: "Studio"}, 2},
		"telepon salah format":        {saved, models.SpaceownerInput{OwnerDisplayName: "Studio", Phone: "abc"}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			store.On("ByID", "u1").Return(tc.user, nil)
			_, err := a.BecomeSpaceowner(t.Context(), "u1", tc.in)
			var invalid InvalidError
			require.ErrorAs(t, err, &invalid)
			assert.Len(t, invalid, tc.want)
		})
	}
	rejected := models.KYCRejected
	for name, tc := range map[string]struct {
		change func(*models.User)
		phone  string
		want   error
	}{
		"email belum diverifikasi":   {func(u *models.User) { u.IsVerified = false }, "", ErrEmailUnverified},
		"telepon belum diverifikasi": {func(u *models.User) { u.PhoneVerified = false }, "", ErrPhoneUnverified},
		"telepon diganti di form":    {func(*models.User) {}, "0899 9999 9999", ErrPhoneUnverified},
		"KYC belum dikirim":          {func(u *models.User) { u.KYCStatus = nil }, "", ErrKYCMissing},
		"KYC ditolak":                {func(u *models.User) { u.KYCStatus = &rejected }, "", ErrKYCMissing},
	} {
		t.Run(name, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{}) // BecomeSpaceowner di store tidak boleh terpanggil.
			u := saved
			tc.change(&u)
			store.On("ByID", "u1").Return(u, nil)
			_, err := a.BecomeSpaceowner(t.Context(), "u1", models.SpaceownerInput{OwnerDisplayName: "Studio", Phone: tc.phone})
			assert.ErrorIs(t, err, tc.want)
		})
	}
	for name, change := range map[string]func(*models.User){
		"nomor +62 di akun Jepang":     func(u *models.User) { u.RegisteredCountry, u.KYCCountry = &japan, &japan },
		"dokumen Jepang di akun ID": func(u *models.User) { u.KYCCountry = &japan },
	} {
		t.Run(name, func(t *testing.T) {
			a, store, _ := newAuth(t, config.Config{})
			u := saved
			change(&u)
			store.On("ByID", "u1").Return(u, nil)
			_, err := a.BecomeSpaceowner(t.Context(), "u1", models.SpaceownerInput{OwnerDisplayName: "Studio"})
			assert.ErrorAs(t, err, new(CountryError))
		})
	}
	t.Run("akun nonaktif", func(t *testing.T) {
		a, store, _ := newAuth(t, config.Config{})
		store.On("ByID", "u1").Return(user("u1", models.RoleCustomer, false), nil)
		_, err := a.BecomeSpaceowner(t.Context(), "u1", full)
		assert.ErrorIs(t, err, ErrInactive)
	})
}

func TestNegaraAkunDiProfil(t *testing.T) {
	p := func(s string) *string { return &s }
	pending := models.KYCPending
	for name, tc := range map[string]struct {
		user      models.User
		in        models.ProfileInput
		wantPhone *string
		rejected  bool
	}{
		"memilih negara dan nomor":     {models.User{}, models.ProfileInput{RegisteredCountry: p("AU"), Phone: p("0412 345 678")}, p("+61412345678"), false},
		"nomor negara lain":            {models.User{}, models.ProfileInput{RegisteredCountry: p("JP"), Phone: p("+62 812 3456 7890")}, nil, true},
		"nomor lama tidak cocok":       {models.User{Phone: p("0812 3456 7890")}, models.ProfileInput{RegisteredCountry: p("AU")}, nil, true},
		"ganti sebelum kirim dokumen":  {models.User{RegisteredCountry: p("ID")}, models.ProfileInput{RegisteredCountry: p("JP"), Phone: p("09012345678")}, p("+819012345678"), false},
		"ganti setelah kirim dokumen":  {models.User{RegisteredCountry: p("ID"), KYCStatus: &pending}, models.ProfileInput{RegisteredCountry: p("JP")}, nil, true},
		"ganti setelah jadi owner":     {models.User{RegisteredCountry: p("ID"), IsSpaceowner: true}, models.ProfileInput{RegisteredCountry: p("JP")}, nil, true},
		"nomor sama, penulisan beda":   {models.User{RegisteredCountry: p("ID"), Phone: p("0812 3456 7890")}, models.ProfileInput{Phone: p("+62 812-3456-7890")}, nil, false},
		"nomor lama dikirim apa adanya": {models.User{RegisteredCountry: p("ID"), Phone: p("+1 555 0100 22")}, models.ProfileInput{Phone: p("+1 555 0100 22")}, p("+1 555 0100 22"), false},
		"customer tanpa negara bebas":  {models.User{}, models.ProfileInput{Phone: p("+1 555 0100 22")}, p("+1 555 0100 22"), false},
	} {
		t.Run(name, func(t *testing.T) {
			err := lockProfile(tc.user, &tc.in)
			if tc.rejected {
				assert.ErrorAs(t, err, new(CountryError))
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantPhone, tc.in.Phone)
		})
	}
}

func TestCheckAccessModeSpaceowner(t *testing.T) {
	a, store, _ := newAuth(t, config.Config{})
	before := user("u1", models.RoleCustomer, true)
	owner := before
	owner.IsSpaceowner = true
	old, err := a.session(t.Context(), before)
	require.NoError(t, err)
	upgraded, err := a.session(t.Context(), owner)
	require.NoError(t, err)

	store.On("ByID", "u1").Return(owner, nil).Once()
	assert.NoError(t, access(a, old.AccessToken), "token sebelum naik tetap berlaku sebagai customer")
	store.On("ByID", "u1").Return(before, nil).Once()
	assert.ErrorIs(t, access(a, upgraded.AccessToken), ErrInvalidToken, "mode space owner sudah dicabut")
}

func TestAvatar(t *testing.T) {
	jpeg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 1000)...)
	png := append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 1000)...)
	webp := append([]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), make([]byte, 1000)...)
	none := (*string)(nil)
	files := func(dir string) []string {
		list, _ := filepath.Glob(filepath.Join(dir, "*"))
		return list
	}

	t.Run("diganti lalu dihapus", func(t *testing.T) {
		dir := t.TempDir()
		a, store, _ := newAuth(t, config.Config{Media: storage.Options{Dir: dir}, PublicAPIURL: "http://api.test"})
		space := filepath.Join(dir, "fotospace.jpg")
		require.NoError(t, os.WriteFile(space, jpeg, 0o600))

		store.On("SetAvatar", "u1", mock.Anything).Return(none, nil).Once()
		first, err := a.SetAvatar(t.Context(), "u1", "Foto Saya.JPG", bytes.NewReader(jpeg))
		require.NoError(t, err)
		assert.Regexp(t, `^http://api\.test/media/avatar-[0-9a-f-]{36}\.jpg$`, first)

		store.On("SetAvatar", "u1", mock.Anything).Return(&first, nil).Once()
		second, err := a.SetAvatar(t.Context(), "u1", "a.webp", bytes.NewReader(webp))
		require.NoError(t, err)
		assert.Len(t, files(dir), 2, "file lama ikut terhapus")

		store.On("SetAvatar", "u1", none).Return(&second, nil).Once()
		require.NoError(t, a.RemoveAvatar(t.Context(), "u1"))
		assert.Equal(t, []string{space}, files(dir), "foto space tidak tersentuh")
	})

	big := append(append([]byte{}, png...), make([]byte, MaxAvatarBytes)...)
	for name, tc := range map[string]struct {
		file string
		body []byte
		want error
	}{
		"teks bernama jpg":     {"a.jpg", []byte("bukan gambar"), ErrImageType},
		"svg":                  {"a.svg", []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"), ErrImageType},
		"html bernama png":     {"a.png", []byte("<html><script>alert(1)</script></html>"), ErrImageType},
		"gambar berekstensi lain": {"a.exe", jpeg, ErrImageType},
		"gif":                  {"a.gif", []byte("GIF89a......"), ErrImageType},
		"file kosong":          {"a.png", nil, ErrImageType},
		"lebih dari 5 MB":      {"a.png", big, ErrImageSize},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			a, _, _ := newAuth(t, config.Config{Media: storage.Options{Dir: dir}}) // SetAvatar di store tidak boleh terpanggil.
			_, err := a.SetAvatar(t.Context(), "u1", tc.file, bytes.NewReader(tc.body))
			assert.ErrorIs(t, err, tc.want)
			assert.Empty(t, files(dir))
		})
	}
	t.Run("database gagal", func(t *testing.T) {
		dir := t.TempDir()
		a, store, _ := newAuth(t, config.Config{Media: storage.Options{Dir: dir}})
		store.On("SetAvatar", "u1", mock.Anything).Return(none, errors.New("putus"))
		_, err := a.SetAvatar(t.Context(), "u1", "a.png", bytes.NewReader(png))
		assert.Error(t, err)
		assert.Empty(t, files(dir), "file baru tidak tertinggal")
	})
}
