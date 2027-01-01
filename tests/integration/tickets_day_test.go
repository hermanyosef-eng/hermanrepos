//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Hari acara: scan, pencairan 3 hari sesudahnya, dan pembatalan dengan refund penuh.
func TestHariEvent(t *testing.T) {
	admin := superadmin(t)
	owner, buyer := verifiedOwner(t), register(t, "RENTER")
	space := newSpace(t, owner, 0, map[string]any{})
	other := register(t, "PROVIDER")
	foreign := newSpace(t, other, 0)
	staffOf := func(who account, spaceID string) (string, string) {
		base := "/owner/spaces/" + spaceID
		call(t, http.StatusOK, http.MethodPost, base+"/staff-pin", who.Token, map[string]any{"pin": "482913"})
		portal := strings.TrimPrefix(get[checkinSettings](t, base+"/checkin-settings", who.Token).StaffURL, "http://app.test")
		token := decode[struct{ Token string }](t, call(t, http.StatusOK, http.MethodPost, portal+"/verify", "", map[string]string{"pin": "482913"})).Token
		return portal + "/tickets", token
	}
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	start := time.Now().In(jakarta).Add(2 * time.Minute)
	status, sent := sendEvent(t, owner.Token, map[string]any{
		"title": "Acara Hari Ini", "description": strings.Repeat("Acara untuk uji scan. ", 3), "city": "Jakarta", "venue": "Gedung Serbaguna",
		"start": start.Format("2006-01-02T15:04"), "end": start.Add(time.Hour).Format("2006-01-02T15:04"),
		"tickets": []map[string]any{{"name": "Reguler", "price": 50_000, "quota": 10}},
	}, "%PDF-1.4 izin")
	require.Equal(t, http.StatusCreated, status)
	e := decode[struct {
		ID      string
		Tickets []struct{ ID string }
	}](t, sent)
	call(t, http.StatusOK, http.MethodPost, "/admin/events/"+e.ID+"/approve", admin.Token, map[string]any{})
	o := decode[ticketOrder](t, call(t, http.StatusCreated, http.MethodPost, "/admissions/"+e.Tickets[0].ID+"/buy", buyer.Token,
		map[string]any{"quantity": 2, "payment_method": "qris"}))
	pay(t, o.URL, "success")
	code := get[[]ticketOrder](t, "/admissions/mine", buyer.Token)[0].Codes[0]

	scan := func(want int, path, token string) envelope {
		return call(t, want, http.MethodPost, path, token, map[string]string{"token": code})
	}
	assert.False(t, decode[struct {
		Already bool `json:"already_scanned"`
	}](t, scan(http.StatusOK, "/owner/events/scan", owner.Token)).Already)
	assert.True(t, decode[struct {
		Already bool `json:"already_scanned"`
	}](t, scan(http.StatusOK, "/owner/events/scan", owner.Token)).Already)
	scan(http.StatusNotFound, "/owner/events/scan", register(t, "PROVIDER").Token)
	scan(http.StatusNotFound, "/admin/events/scan", admin.Token)

	// Staf memakai sesi PIN portal check-in.
	desk, staff := staffOf(owner, space.ID)
	assert.True(t, decode[struct {
		Already bool `json:"already_scanned"`
	}](t, scan(http.StatusOK, desk, staff)).Already)
	foreignDesk, foreignStaff := staffOf(other, foreign.ID)
	scan(http.StatusNotFound, foreignDesk, foreignStaff)
	scan(http.StatusUnauthorized, desk, foreignStaff)
	scan(http.StatusUnauthorized, desk, owner.Token)

	// Laporan admin memuat komisi tiket.
	report := get[struct {
		Tickets []struct {
			Title      string `json:"event_title"`
			Gross      int64  `json:"gross_amount"`
			Commission int64  `json:"commission_amount"`
		}
	}](t, "/admin/reports/finance", admin.Token)
	found := false
	for _, row := range report.Tickets {
		if row.Title == "Acara Hari Ini" {
			found = true
			assert.Equal(t, []int64{100_000, 20_000}, []int64{row.Gross, row.Commission})
		}
	}
	assert.True(t, found)

	type finance struct {
		Totals []struct {
			Revenue int64 `json:"total_revenue"`
			Pending int64 `json:"pending_payout"`
		}
	}
	type payouts struct{ Balances []struct{ Available int64 } }
	totals := get[finance](t, "/owner/finance", owner.Token).Totals
	require.Len(t, totals, 1)
	assert.Equal(t, []int64{80_000, 80_000}, []int64{totals[0].Revenue, totals[0].Pending}, "ditahan sampai 3 hari sesudah acara")

	// Mundurkan acaranya 4 hari.
	conn, err := pgx.Connect(t.Context(), schemaDSN("booking"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	_, err = conn.Exec(t.Context(), `UPDATE events SET start_time = start_time - interval '4 days', end_time = end_time - interval '4 days' WHERE id = $1`, e.ID)
	require.NoError(t, err)
	balances := get[payouts](t, "/owner/payouts", owner.Token).Balances
	require.Len(t, balances, 1)
	assert.Equal(t, int64(80_000), balances[0].Available)
	assert.Equal(t, "EVENT_CLOSED", call(t, http.StatusConflict, http.MethodPost, "/admin/events/"+e.ID+"/cancel", admin.Token, map[string]string{"reason": "terlambat"}).code())
	assert.Equal(t, "TICKET_DAY", scan(http.StatusConflict, "/owner/events/scan", owner.Token).code())

	// Dimajukan lagi, lalu dibatalkan: refund penuh, tidak ada pendapatan, tiket tidak berlaku.
	_, err = conn.Exec(t.Context(), `UPDATE events SET start_time = now() + interval '1 day', end_time = now() + interval '2 days' WHERE id = $1`, e.ID)
	require.NoError(t, err)
	call(t, http.StatusNotFound, http.MethodPost, "/admin/events/"+e.ID+"/cancel", owner.Token, map[string]string{"reason": "x"})
	call(t, http.StatusOK, http.MethodPost, "/admin/events/"+e.ID+"/cancel", admin.Token, map[string]string{"reason": "Penyelenggara batal"})
	mine := get[[]ticketOrder](t, "/admissions/mine", buyer.Token)
	require.Len(t, mine, 1)
	assert.Equal(t, "REFUNDED", mine[0].Status)
	assert.EqualValues(t, 100_000, balanceOf(t, buyer))
	assert.Empty(t, get[finance](t, "/owner/finance", owner.Token).Totals)
	assert.Equal(t, "TICKET_VOID", scan(http.StatusConflict, "/owner/events/scan", owner.Token).code())
	call(t, http.StatusConflict, http.MethodDelete, "/owner/events/"+e.ID, owner.Token, nil)
}
