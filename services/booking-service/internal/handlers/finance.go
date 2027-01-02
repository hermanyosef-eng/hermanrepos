package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/document"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

// financeRoutes memasang voucher, tier komisi, dan laporan. Rute admin menjawab 404 untuk selain admin.
func (h *Handler) financeRoutes(r *gin.Engine, secret string) {
	r.POST("/api/v1/vouchers/validate", middleware.Auth(secret, models.RoleCustomer), h.validateVoucher)
	h.promoRoutes(r, secret)

	admin := r.Group("/api/v1/admin", middleware.HiddenAdmin(secret))
	h.voucherRoutes(admin, models.VoucherByAdmin)
	admin.GET("/commission-tiers", h.tiers)
	admin.PUT("/commission-tiers", superadminOnly, h.saveTiers)
	admin.GET("/reports/finance", h.report(true))
	h.taxRoutes(admin)

	owner := r.Group("/api/v1/owner", middleware.Owner(secret))
	owner.GET("/vouchers/platform", h.platformVouchers)
	owner.PUT("/vouchers/platform/:id", validID, h.activateVoucher(true))
	owner.DELETE("/vouchers/platform/:id", validID, h.activateVoucher(false))
	h.voucherRoutes(owner, models.VoucherByOwner)
	partner := r.Group("/api/v1/owner", middleware.Capability(secret, "spaces", "events", "experiences"))
	partner.GET("/reports/finance", h.report(false))
	admin.GET("/analytics", h.adminAnalytics)
	admin.GET("/archive", h.archive)
	h.payoutRoutes(admin, partner, middleware.PIN(secret))
}

// superadminOnly dipasang setelah pemeriksaan admin, untuk pengaturan yang berlaku ke seluruh platform.
func superadminOnly(c *gin.Context) {
	if middleware.Role(c) != models.RoleSuperadmin {
		response.Fail(c, http.StatusForbidden, "FORBIDDEN", "Hanya superadmin yang bisa mengubah pengaturan ini")
	}
}

// voucherRoutes: role menentukan voucher mana yang terlihat, jadi owner tidak pernah bisa menyentuh voucher admin atau owner lain.
func (h *Handler) voucherRoutes(g *gin.RouterGroup, role string) {
	g.GET("/vouchers", func(c *gin.Context) {
		list, err := h.svc.Vouchers(c, role, middleware.UserID(c))
		if err != nil {
			response.Internal(c, err)
			return
		}
		response.OK(c, http.StatusOK, "OK", list)
	})
	g.POST("/vouchers", func(c *gin.Context) {
		var in models.VoucherInput
		if err := c.ShouldBindJSON(&in); err != nil {
			badJSON(c)
			return
		}
		h.saveVoucher(c, role, "", in)
	})
	g.PATCH("/vouchers/:id", validID, func(c *gin.Context) {
		v, err := h.svc.Voucher(c, role, middleware.UserID(c), c.Param("id"))
		if err != nil {
			failFinance(c, err)
			return
		}
		// Field yang tidak dikirim tetap memakai isi lamanya.
		in := v.VoucherInput
		if err := json.NewDecoder(c.Request.Body).Decode(&in); err != nil {
			badJSON(c)
			return
		}
		h.saveVoucher(c, role, v.ID, in)
	})
	// Tanpa ?code= dibuatkan kode baru.
	g.GET("/vouchers/code", func(c *gin.Context) {
		code := c.Query("code")
		if len(code) > 64 {
			badJSON(c)
			return
		}
		out, err := h.svc.CheckCode(c, code)
		promoReply(c, "OK", out, err)
	})
	g.DELETE("/vouchers/:id", validID, func(c *gin.Context) {
		if err := h.svc.DeleteVoucher(c, role, middleware.UserID(c), c.Param("id")); err != nil {
			failFinance(c, err)
			return
		}
		response.OK(c, http.StatusOK, "Voucher dihapus", nil)
	})
}

func (h *Handler) adminAnalytics(c *gin.Context) {
	list, err := h.svc.PlatformAnalytics(c)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) saveVoucher(c *gin.Context, role, id string, in models.VoucherInput) {
	if in.SpaceID != nil && !optionalID(*in.SpaceID) {
		badJSON(c)
		return
	}
	v, err := h.svc.SaveVoucher(c, role, middleware.UserID(c), id, in)
	if err != nil {
		failFinance(c, err)
		return
	}
	status := http.StatusOK
	if id == "" {
		status = http.StatusCreated
	}
	response.OK(c, status, "Voucher disimpan", v)
}

func badJSON(c *gin.Context) {
	response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
}

func failFinance(c *gin.Context, err error) {
	var input services.InvalidInput
	var voucher models.VoucherError
	switch {
	case errors.As(err, &input):
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum lengkap atau tidak valid", input...)
	case errors.As(err, &voucher):
		response.Fail(c, http.StatusUnprocessableEntity, voucher.Code, voucher.Msg)
	case errors.Is(err, repository.ErrVoucherNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Voucher tidak ditemukan")
	case errors.Is(err, repository.ErrCodeTaken):
		response.Fail(c, http.StatusConflict, "VOUCHER_CODE_TAKEN", "Kode voucher ini sudah dipakai. Pilih kode lain.")
	case errors.Is(err, repository.ErrTiersChanged):
		response.Fail(c, http.StatusConflict, "TIERS_CHANGED", "Tier komisi baru saja diubah admin lain. Muat ulang halaman.")
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking tidak ditemukan")
	case errors.Is(err, services.ErrUnpaid):
		response.Fail(c, http.StatusConflict, "BOOKING_UNPAID", "Invoice tersedia setelah booking dibayar")
	default:
		failBooking(c, err)
	}
}

func (h *Handler) platformVouchers(c *gin.Context) {
	list, err := h.svc.PlatformVouchers(c, middleware.UserID(c))
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) activateVoucher(on bool) gin.HandlerFunc {
	msg := map[bool]string{true: "Voucher platform aktif di semua space kamu", false: "Voucher platform dimatikan di space kamu"}[on]
	return func(c *gin.Context) {
		if err := h.svc.ActivateVoucher(c, middleware.UserID(c), c.Param("id"), on); err != nil {
			failFinance(c, err)
			return
		}
		response.OK(c, http.StatusOK, msg, nil)
	}
}

func (h *Handler) validateVoucher(c *gin.Context) {
	var in struct {
		Code     string `json:"code" binding:"required,max=64"`
		SpaceID  string `json:"space_id" binding:"required,max=36"`
		Subtotal int64  `json:"subtotal_amount" binding:"min=0,max=1000000000000"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || !uuidRe.MatchString(in.SpaceID) {
		badJSON(c)
		return
	}
	out, err := h.svc.ValidateVoucher(c, in.Code, in.SpaceID, in.Subtotal)
	if err != nil {
		failFinance(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Voucher berlaku", out)
}

func (h *Handler) tiers(c *gin.Context) {
	list, err := h.svc.Tiers(c)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) saveTiers(c *gin.Context) {
	var in models.TiersInput
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	list, err := h.svc.SaveTiers(c, in)
	if err != nil {
		failFinance(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Tier komisi disimpan", list)
}

// language memakai ?lang=, atau bahasa deployment ini kalau kosong atau tidak dikenal.
func (h *Handler) language(c *gin.Context) string {
	if lang := c.Query("lang"); slices.Contains(document.Locales, lang) {
		return lang
	}
	return h.locale
}

func attachment(c *gin.Context, name, contentType string, body []byte) {
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, contentType, body)
}

func (h *Handler) receipt(c *gin.Context) {
	r, err := h.svc.Receipt(c, actor(c), c.Param("id"))
	if err != nil {
		failFinance(c, err)
		return
	}
	body, err := document.Receipt(r, h.language(c))
	if err != nil {
		response.Internal(c, err)
		return
	}
	attachment(c, *r.InvoiceNumber+".pdf", "application/pdf", body)
}

// reportMonth membaca month dan year. Keduanya kosong berarti bulan ini.
func reportMonth(c *gin.Context, now time.Time) (time.Time, bool) {
	month, year := int(now.Month()), now.Year()
	for key, into := range map[string]*int{"month": &month, "year": &year} {
		if raw := c.Query(key); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil {
				return now, false
			}
			*into = n
		}
	}
	return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC), month >= 1 && month <= 12 && year >= 2020 && year <= 2100
}

// report melayani JSON untuk halaman, dan file saat format=csv atau pdf.
func (h *Handler) report(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		format := c.Query("format")
		month, ok := reportMonth(c, time.Now().In(h.home))
		if !ok || !slices.Contains([]string{"", "json", "csv", "pdf"}, format) {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "month harus 1 sampai 12, year 4 digit, dan format csv atau pdf")
			return
		}
		owner, limit := middleware.UserID(c), 0
		if admin {
			owner = ""
		}
		asFile := format == "csv" || format == "pdf"
		if !asFile {
			limit = models.ReportPreview
		}
		out, err := h.svc.Report(c, owner, month, limit)
		if err != nil {
			response.Internal(c, err)
			return
		}
		if !asFile {
			response.OK(c, http.StatusOK, "OK", out)
			return
		}
		name := "lockinspace-tax-report-" + month.Format("2006-01") + "." + format
		if format == "csv" {
			body, err := document.CSV(out, admin, h.language(c))
			if err != nil {
				response.Internal(c, err)
				return
			}
			attachment(c, name, "text/csv; charset=utf-8", body)
			return
		}
		body, err := document.PDF(out, admin, h.language(c), time.Now())
		if err != nil {
			response.Internal(c, err)
			return
		}
		attachment(c, name, "application/pdf", body)
	}
}
