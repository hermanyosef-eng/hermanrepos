package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/logger"
	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
)

// SpaceStore menyimpan space dan room-nya. Implementasinya repository.Repo. providerID kosong berarti admin.
type SpaceStore interface {
	SetPricing(ctx context.Context, roomID string, p models.Pricing) error
	CreateSpace(ctx context.Context, providerID, slug string, active bool, in models.SpaceInput) (models.Space, error)
	UpdateSpace(ctx context.Context, id, providerID string, in models.SpaceInput) (models.Space, error)
	OwnedBy(ctx context.Context, id, providerID string) (models.Space, error)
	ActiveByID(ctx context.Context, id string) (models.Space, error)

	Rooms(ctx context.Context, spaceID string) ([]models.Room, error)
	Room(ctx context.Context, id string) (models.Room, error)
	CreateRoom(ctx context.Context, spaceID, providerID string, in models.RoomInput) (models.Room, error)
	UpdateRoom(ctx context.Context, room models.Room, providerID string, in models.RoomInput) (models.Room, error)

	// CategoriesActive memeriksa slug atau ID kategori.
	CategoriesActive(ctx context.Context, refs []string) (bool, error)

	CalendarToken(ctx context.Context, roomID string, rotate bool) (string, error)
	RoomCalendar(ctx context.Context, roomID, token string) (models.RoomCalendar, error)
}

// Accounts tahu negara tempat akun terdaftar. Implementasinya services.Owners.
type Accounts interface {
	// Country kosong berarti akunnya belum memilih negara.
	Country(ctx context.Context, userID string) (string, error)
}

type spaceHandler struct {
	store    SpaceStore
	accounts Accounts
}

// SpaceRoutes memasang pendaftaran dan perubahan space beserta room-nya.
func SpaceRoutes(r *gin.Engine, store SpaceStore, accounts Accounts, jwtSecret string) {
	h := &spaceHandler{store, accounts}
	v1, owner := r.Group("/api/v1"), middleware.Owner(jwtSecret)
	v1.POST("/spaces", owner, h.createSpace)
	v1.PATCH("/spaces/:id", owner, validID, h.patchSpace)
	v1.POST("/provider/spaces", owner, h.createSpace)
	v1.PUT("/provider/spaces/:id", owner, validID, h.updateSpace)

	// Nama parameternya mengikuti /spaces/:slug, tetapi isinya ID space.
	v1.GET("/spaces/:slug/rooms", perCountry, spaceID, h.publicRooms)
	v1.POST("/spaces/:slug/rooms", owner, spaceID, h.createRoom)
	v1.GET("/provider/spaces/:id/rooms", owner, validID, h.ownerRooms)
	v1.PATCH("/rooms/:id", owner, validID, h.updateRoom)
	v1.PUT("/provider/rooms/:id/pricing", owner, validID, h.setPricing)
	v1.DELETE("/rooms/:id", owner, validID, h.deactivateRoom)
	v1.POST("/rooms/:id/calendar-token", owner, validID, h.calendarToken)
	// Feed-nya disusun booking-service, pemilik jadwalnya. Yang diperiksa di sini hanya token-nya.
	r.POST("/internal/rooms/:id/calendar", middleware.Internal(jwtSecret), validID, h.roomCalendar)
}

func spaceID(c *gin.Context) {
	c.Params = append(c.Params, gin.Param{Key: "id", Value: c.Param("slug")})
	validID(c)
}

// manager adalah pemilik yang boleh mengubah datanya; kosong untuk admin, yang boleh mengubah space siapa pun.
func manager(c *gin.Context) string {
	if middleware.IsAdmin(c) {
		return ""
	}
	return middleware.UserID(c)
}

var countryNames = map[string]string{"ID": "Indonesia", "AU": "Australia", "JP": "Jepang"}

// countryAllowed memastikan space berada di negara akun pemiliknya. Kalau auth-service tidak menjawab, space tidak disimpan.
func (h *spaceHandler) countryAllowed(c *gin.Context, country string) bool {
	country = models.CountryOr(country)
	if !models.CountryEnabled(country) {
		return true // Ditolak SpaceInput.Validate dengan pesan yang lebih tepat.
	}
	registered, err := h.accounts.Country(c, middleware.UserID(c))
	switch {
	case err != nil:
		logger.Note(c.Writer, "negara akun tidak bisa dicek: "+err.Error())
		response.Fail(c, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Layanan sedang tidak tersedia, coba lagi sebentar lagi")
	case registered == "":
		response.Fail(c, http.StatusForbidden, "COUNTRY_UNSET", "Pilih negara akun dan kirim identitas dulu sebelum mendaftarkan space")
	case registered != country:
		response.Fail(c, http.StatusForbidden, "COUNTRY_LOCKED", "Akun Space Owner Anda terdaftar di "+countryNames[registered]+
			". Untuk mendaftarkan space di luar negeri, silakan buat akun baru sesuai negara tersebut.")
	default:
		return true
	}
	return false
}

// categoryAllowed menolak kategori yang tidak ada atau sudah dinonaktifkan admin.
func (h *spaceHandler) categoryAllowed(c *gin.Context, refs ...string) bool {
	ok, err := h.store.CategoriesActive(c, refs)
	if err != nil {
		reply(c, 0, "", nil, err)
	} else if !ok {
		response.Fail(c, http.StatusUnprocessableEntity, "CATEGORY_UNAVAILABLE", "Kategori ini tidak tersedia lagi. Pilih kategori lain.")
	}
	return ok && err == nil
}

func validSpace(c *gin.Context, in *models.SpaceInput) []string {
	errs := in.Validate()
	if !middleware.IsAdmin(c) {
		errs = append(errs, models.ReservedHost(in.HostDisplayName)...)
	}
	return errs
}

func (h *spaceHandler) createSpace(c *gin.Context) {
	var in models.SpaceInput
	if !bind(c, &in) || !h.countryAllowed(c, in.Country) || invalid(c, validSpace(c, &in)) {
		return
	}
	categories := []string{in.CategoryID}
	for _, room := range in.Rooms {
		categories = append(categories, room.Category)
	}
	if !h.categoryAllowed(c, categories...) {
		return
	}
	// Space milik admin langsung tayang: yang menyetujuinya memang admin juga.
	live, msg := middleware.IsAdmin(c), "Space dikirim. Tayang setelah disetujui admin."
	if live {
		msg = "Space sudah tayang"
	}
	s, err := h.store.CreateSpace(c, middleware.UserID(c), makeSlug(in.Title), live, in)
	reply(c, http.StatusCreated, msg, s, err)
}

func (h *spaceHandler) updateSpace(c *gin.Context) {
	var in models.SpaceInput
	if !bind(c, &in) {
		return
	}
	s, err := h.store.OwnedBy(c, c.Param("id"), middleware.UserID(c))
	if err != nil {
		reply(c, 0, "", nil, err)
		return
	}
	h.save(c, s, in)
}

// patchSpace mengubah kolom yang dikirim saja; sisanya tetap. Hasil akhirnya diperiksa dengan aturan pendaftaran.
func (h *spaceHandler) patchSpace(c *gin.Context) {
	s, err := h.store.OwnedBy(c, c.Param("id"), middleware.UserID(c))
	if err != nil {
		reply(c, 0, "", nil, err)
		return
	}
	in := s.Input()
	in.Media, in.OperatingHours = nil, nil // Daftar diganti utuh, bukan digabung per item.
	if !bind(c, &in) {
		return
	}
	if in.Media == nil {
		in.Media = s.Media
	}
	if in.OperatingHours == nil {
		in.OperatingHours = s.OperatingHours
	}
	h.save(c, s, in)
}

func (h *spaceHandler) save(c *gin.Context, s models.Space, in models.SpaceInput) {
	in.Rooms = nil // Room diubah lewat /rooms/:id.
	in.PolicyInput.Fill(s.Policy)
	// Space yang sudah telanjur di negara lain tetap bisa diedit; yang dikunci adalah perpindahannya.
	if models.CountryOr(in.Country) != s.Country && !h.countryAllowed(c, in.Country) {
		return
	}
	if invalid(c, validSpace(c, &in)) {
		return
	}
	// Kategori yang dinonaktifkan setelah dipakai boleh tetap; yang ditolak adalah memilihnya lagi.
	if in.CategoryID != s.CategoryID && !h.categoryAllowed(c, in.CategoryID) {
		return
	}
	s, err := h.store.UpdateSpace(c, s.ID, s.ProviderID, in)
	reply(c, http.StatusOK, "Space disimpan", s, err)
}

func (h *spaceHandler) publicRooms(c *gin.Context) {
	s, err := h.store.ActiveByID(c, c.Param("id"))
	if err == nil && s.Country != geoip.Country(c) {
		err = repository.ErrNotFound
	}
	reply(c, http.StatusOK, "OK", s.Rooms, err)
}

func (h *spaceHandler) ownerRooms(c *gin.Context) {
	s, err := h.store.OwnedBy(c, c.Param("id"), manager(c))
	if err != nil {
		reply(c, 0, "", nil, err)
		return
	}
	list, err := h.store.Rooms(c, s.ID)
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *spaceHandler) createRoom(c *gin.Context) {
	s, err := h.store.OwnedBy(c, c.Param("id"), manager(c))
	if err != nil {
		reply(c, 0, "", nil, err)
		return
	}
	var in models.RoomInput
	if !bind(c, &in) || invalid(c, in.Validate(s.OperatingHours)) || !h.categoryAllowed(c, in.Category) {
		return
	}
	room, err := h.store.CreateRoom(c, s.ID, manager(c), in)
	replyRoom(c, http.StatusCreated, "Room ditambahkan", room, err)
}

// ownedRoom memuat room beserta space-nya. false berarti error sudah dikirim; room milik orang lain dianggap tidak ada.
func (h *spaceHandler) ownedRoom(c *gin.Context) (models.Room, models.Space, bool) {
	room, err := h.store.Room(c, c.Param("id"))
	var s models.Space
	if err == nil {
		s, err = h.store.OwnedBy(c, room.SpaceID, manager(c))
	}
	if err != nil {
		reply(c, 0, "", nil, err)
	}
	return room, s, err == nil
}

// updateRoom mengubah kolom yang dikirim saja; sisanya tetap.
func (h *spaceHandler) updateRoom(c *gin.Context) {
	room, s, ok := h.ownedRoom(c)
	if !ok {
		return
	}
	in := room.Input()
	if !bind(c, &in) || invalid(c, in.Validate(s.OperatingHours)) || in.Category != room.Category && !h.categoryAllowed(c, in.Category) {
		return
	}
	room, err := h.store.UpdateRoom(c, room, manager(c), in)
	replyRoom(c, http.StatusOK, "Room disimpan", room, err)
}

func (h *spaceHandler) deactivateRoom(c *gin.Context) {
	room, _, ok := h.ownedRoom(c)
	if !ok {
		return
	}
	in, off := room.Input(), false
	in.IsActive = &off
	room, err := h.store.UpdateRoom(c, room, manager(c), in)
	replyRoom(c, http.StatusOK, "Room dinonaktifkan", room, err)
}

// calendarToken mengirim kunci feed kalender ke pemilik room. {"rotate": true} menggantinya.
func (h *spaceHandler) calendarToken(c *gin.Context) {
	room, _, ok := h.ownedRoom(c)
	if !ok {
		return
	}
	var in struct {
		Rotate bool `json:"rotate"`
	}
	if !bind(c, &in) {
		return
	}
	token, err := h.store.CalendarToken(c, room.ID, in.Rotate)
	c.Header("Cache-Control", "no-store")
	reply(c, http.StatusOK, "OK", gin.H{"token": token}, err)
}

func (h *spaceHandler) roomCalendar(c *gin.Context) {
	var in struct {
		Token string `json:"token" binding:"max=64"`
	}
	if !bind(c, &in) {
		return
	}
	out, err := h.store.RoomCalendar(c, c.Param("id"), in.Token)
	reply(c, http.StatusOK, "OK", out, err)
}

func replyRoom(c *gin.Context, status int, msg string, room models.Room, err error) {
	switch {
	case errors.Is(err, repository.ErrLastRoom):
		response.Fail(c, http.StatusConflict, "LAST_ROOM", "Space harus punya minimal satu room aktif")
	case errors.Is(err, repository.ErrRoomLimit):
		response.Fail(c, http.StatusConflict, "ROOM_LIMIT", "Satu space maksimal punya 50 room")
	default:
		reply(c, status, msg, room, err)
	}
}

func (h *spaceHandler) setPricing(c *gin.Context) {
	room, _, ok := h.ownedRoom(c)
	if !ok {
		return
	}
	var in models.Pricing
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	err := h.store.SetPricing(c, room.ID, in)
	reply(c, http.StatusOK, "Harga ruangan disimpan", in, err)
}
