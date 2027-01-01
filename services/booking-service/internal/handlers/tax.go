package handlers

import (
	"bytes"
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
)

// taxRoutes: saldo pajak titipan, setorannya ke pemerintah, dan unduhan per masa pajak.
func (h *Handler) taxRoutes(admin *gin.RouterGroup) {
	admin.GET("/tax", h.tax)
	admin.PUT("/tax/ppn", superadminOnly, h.setPPN)
	admin.GET("/tax/export", h.taxExport)
	admin.POST("/tax/remittances", h.addRemittance)
	admin.DELETE("/tax/remittances/:id", validID, superadminOnly, h.voidRemittance)
}

func (h *Handler) tax(c *gin.Context) {
	out, _, err := h.svc.Tax(c, h.home.String())
	if err != nil {
		response.Internal(c, err)
		return
	}
	if out.PPNEnabled, err = h.svc.PPN(c); err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", out)
}

func (h *Handler) setPPN(c *gin.Context) {
	var in struct {
		Enabled *bool `json:"enabled" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Data setoran pajak tidak valid")
		return
	}
	if err := h.svc.SetPPN(c, *in.Enabled, middleware.UserID(c)); err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Setelan PPN disimpan", nil)
}

func (h *Handler) addRemittance(c *gin.Context) {
	var in struct {
		Currency  string `json:"currency"`
		Period    string `json:"period"`
		Amount    int64  `json:"amount"`
		PaidOn    string `json:"paid_on"`
		Reference string `json:"reference"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Data setoran pajak tidak valid")
		return
	}
	m := models.Remittance{Currency: in.Currency, Period: in.Period, Amount: in.Amount, PaidOn: in.PaidOn, Reference: in.Reference}
	if errs := m.Validate(time.Now().In(h.home)); len(errs) > 0 {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", errs[0])
		return
	}
	switch err := h.svc.AddRemittance(c, m, middleware.UserID(c), h.home.String()); {
	case errors.Is(err, repository.ErrTaxAmount):
		response.Fail(c, http.StatusUnprocessableEntity, "TAX_AMOUNT", "Jumlah setoran melebihi pajak yang belum disetor")
	case errors.Is(err, repository.ErrState):
		response.Fail(c, http.StatusConflict, "TAX_REFERENCE", "Nomor bukti ini sudah dicatat")
	case err != nil:
		response.Internal(c, err)
	default:
		response.OK(c, http.StatusCreated, "Setoran dicatat", nil)
	}
}

func (h *Handler) voidRemittance(c *gin.Context) {
	switch err := h.svc.VoidRemittance(c, c.Param("id")); {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Setoran tidak ditemukan")
	case err != nil:
		response.Internal(c, err)
	default:
		response.OK(c, http.StatusOK, "Setoran dibatalkan", nil)
	}
}

// taxExport: rincian satu masa pajak, pungutan dan pengembaliannya, lalu setoran untuk masa itu.
func (h *Handler) taxExport(c *gin.Context) {
	month := c.Query("month")
	if _, err := time.Parse("2006-01", month); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "month harus berformat YYYY-MM")
		return
	}
	out, entries, err := h.svc.Tax(c, h.home.String())
	if err != nil {
		response.Internal(c, err)
		return
	}
	head := []string{"Tanggal", "Sumber", "Referensi", "Mata uang", "Pajak"}
	if h.language(c) != "id" {
		head = []string{"Date", "Source", "Reference", "Currency", "Tax"}
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write(head)
	for _, e := range entries {
		if e.Date.Format("2006-01") == month {
			_ = w.Write([]string{e.Date.Format(time.DateOnly), e.Source, e.Reference, e.Currency, strconv.FormatInt(e.Amount, 10)})
		}
	}
	for _, m := range out.Remittances {
		if m.Period == month {
			ref := m.Reference
			if strings.ContainsAny(ref[:1], "=+-@") { // Isian bebas tidak boleh dibaca Excel sebagai rumus.
				ref = "'" + ref
			}
			_ = w.Write([]string{m.PaidOn, "remittance", ref, m.Currency, strconv.FormatInt(-m.Amount, 10)})
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		response.Internal(c, err)
		return
	}
	attachment(c, "lockinspace-tax-"+month+".csv", "text/csv; charset=utf-8", buf.Bytes())
}
