package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/document"
	"lockinspace/booking-service/internal/response"
)

// exportPayouts: CSV payout yang diajukan dalam satu bulan (zona waktu deployment), termasuk yang sudah diarsipkan.
func (h *Handler) exportPayouts(c *gin.Context) {
	month, ok := reportMonth(c, time.Now().In(h.home))
	if !ok {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "month harus 1 sampai 12 dan year 4 digit")
		return
	}
	from := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, h.home)
	list, err := h.svc.PayoutsBetween(c, from, from.AddDate(0, 1, 0))
	if err != nil {
		response.Internal(c, err)
		return
	}
	body, err := document.PayoutCSV(list, h.home)
	if err != nil {
		response.Internal(c, err)
		return
	}
	attachment(c, "lockinspace-payouts-"+from.Format("2006-01")+".csv", "text/csv; charset=utf-8", body)
}
