//go:build integration

package integration

import (
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ownerPayouts struct {
	Balances []struct {
		Currency  string `json:"currency"`
		Available int64  `json:"available"`
	} `json:"balances"`
	KYCVerified bool `json:"kyc_verified"`
	BankAccount *struct {
		AccountNumber string `json:"account_number"`
	} `json:"bank_account"`
	Payouts []payoutRow `json:"payouts"`
}

type payoutRow struct {
	ID            string  `json:"id"`
	Status        string  `json:"status"`
	Amount        int64   `json:"amount"`
	AccountNumber string  `json:"account_number"`
	AdminNote     *string `json:"admin_note"`
}

func available(t *testing.T, owner account) int64 {
	t.Helper()
	return get[ownerPayouts](t, "/owner/payouts", owner.Token).Balances[0].Available
}

// finish memundurkan jadwal booking supaya sesinya sudah selesai dan pendapatannya siap ditarik.
func finish(t *testing.T, bookingID string) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), bookingDSN)
	require.NoError(t, err)
	defer conn.Close(t.Context())
	tag, err := conn.Exec(t.Context(), `UPDATE bookings SET (start_time, end_time, checked_in_at) = (SELECT start_time - d, end_time - d, checked_in_at - d
		FROM (SELECT make_interval(days => ceil(extract(epoch FROM end_time - now()) / 86400)::int + 4) AS d) x) WHERE id = $1`, bookingID)
	require.NoError(t, err)
	require.Equal(t, int64(1), tag.RowsAffected())
}

func verifiedOwner(t *testing.T) account {
	t.Helper()
	owner := register(t, "PROVIDER")
	k := submitKYC(t, owner)
	call(t, http.StatusOK, http.MethodPatch, "/admin/kyc/"+k.ID+"/review", superadmin(t).Token, map[string]string{"status": "VERIFIED"})
	return owner
}

func TestPayout(t *testing.T) {
	owner, other, customer, admin := register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER"), superadmin(t)
	s := newSpace(t, owner, 0)
	ask := func(want int, amount int64) envelope {
		return call(t, want, http.MethodPost, "/owner/payouts", owner.Token, map[string]int64{"amount": amount})
	}
	done := confirmedBooking(t, customer, s, 9, 13)
	confirmedBooking(t, customer, s, 14, 16) // Belum berlangsung, jadi pendapatannya masih ditahan.
	finish(t, done)

	assert.Equal(t, "PAYOUT_KYC", ask(http.StatusForbidden, 1).code())
	assert.Zero(t, available(t, owner), "ditahan sampai identitas terverifikasi")
	k := submitKYC(t, owner)
	call(t, http.StatusOK, http.MethodPatch, "/admin/kyc/"+k.ID+"/review", admin.Token, map[string]string{"status": "VERIFIED"})
	assert.Equal(t, "PAYOUT_BANK_MISSING", ask(http.StatusBadRequest, 1).code())
	call(t, http.StatusCreated, http.MethodPost, "/bank-accounts/link", owner.Token, map[string]string{"bank_code": "BCA", "account_number": "1234567890"})

	total := share(4)
	require.Equal(t, total, available(t, owner))
	assert.Equal(t, "PAYOUT_BALANCE", ask(http.StatusBadRequest, total+1).code())

	// Sepuluh permintaan bersamaan untuk seluruh saldo: hanya satu yang boleh berhasil.
	var wg sync.WaitGroup
	var mu sync.Mutex
	statuses := map[int]int{}
	for range 10 {
		wg.Go(func() {
			status, _, err := send(http.MethodPost, gatewayURL+"/api/v1/owner/payouts", owner.Token, map[string]int64{"amount": total})
			mu.Lock()
			defer mu.Unlock()
			assert.NoError(t, err)
			statuses[status]++
		})
	}
	wg.Wait()
	assert.Equal(t, map[int]int{http.StatusCreated: 1, http.StatusBadRequest: 9}, statuses)
	assert.Zero(t, available(t, owner))

	mine := get[ownerPayouts](t, "/owner/payouts", owner.Token)
	require.Len(t, mine.Payouts, 1)
	p := mine.Payouts[0]
	assert.Equal(t, "••••••7890", p.AccountNumber)
	assert.Equal(t, "••••••7890", mine.BankAccount.AccountNumber)
	assert.Empty(t, get[ownerPayouts](t, "/owner/payouts", other.Token).Payouts, "payout owner lain tidak terlihat")

	path := "/admin/payouts/" + p.ID
	reject := map[string]string{"status": "REJECTED", "admin_note": "Nama rekening berbeda"}
	for _, token := range []string{"", customer.Token, owner.Token} {
		call(t, http.StatusNotFound, http.MethodGet, "/admin/payouts", token, nil)
		call(t, http.StatusNotFound, http.MethodPatch, path, token, reject)
	}
	assert.Equal(t, "1234567890", get[[]payoutRow](t, "/admin/payouts?status=PENDING", admin.Token)[0].AccountNumber)

	setOwner := func(id string) { bookingSQL(t, `UPDATE payout_requests SET owner_id = $2 WHERE id = $1`, p.ID, id) }
	setOwner(admin.User.ID)
	assert.Equal(t, "PAYOUT_OWN", call(t, http.StatusForbidden, http.MethodPatch, path, admin.Token, reject).code(), "penarikan sendiri")
	setOwner(owner.User.ID)

	// Dua admin menolak bersamaan: saldo hanya kembali sekali.
	statuses = map[int]int{}
	for range 5 {
		wg.Go(func() {
			status, _, err := send(http.MethodPatch, gatewayURL+"/api/v1"+path, admin.Token, reject)
			mu.Lock()
			defer mu.Unlock()
			assert.NoError(t, err)
			statuses[status]++
		})
	}
	wg.Wait()
	assert.Equal(t, map[int]int{http.StatusOK: 1, http.StatusConflict: 4}, statuses)
	assert.Equal(t, total, available(t, owner), "saldo kembali utuh")

	again := decode[payoutRow](t, ask(http.StatusCreated, total-1000))
	for _, status := range []string{"PROCESSING", "PAID"} {
		call(t, http.StatusOK, http.MethodPatch, "/admin/payouts/"+again.ID, admin.Token, map[string]string{"status": status})
	}
	assert.Equal(t, "PAYOUT_FINAL", call(t, http.StatusConflict, http.MethodPatch, "/admin/payouts/"+again.ID, admin.Token, reject).code())
	assert.Equal(t, int64(1000), available(t, owner))
}

func TestHapusAkun(t *testing.T) {
	owner, customer, admin := verifiedOwner(t), register(t, "RENTER"), superadmin(t)
	call(t, http.StatusCreated, http.MethodPost, "/bank-accounts/link", owner.Token, map[string]string{"bank_code": "BCA", "account_number": "1234567890"})
	s := newSpace(t, owner, 0)
	id := confirmedBooking(t, customer, s, 9, 11)
	remove := func(want int, a account, pass, confirm string) string {
		return call(t, want, http.MethodPost, "/profile/delete-account", a.Token, map[string]string{"current_password": pass, "confirm": confirm}).code()
	}
	assert.Equal(t, "UNAUTHORIZED", remove(http.StatusUnauthorized, account{}, password, "HAPUS"))
	assert.Equal(t, "CONFIRM_REQUIRED", remove(http.StatusUnprocessableEntity, customer, password, "ya"))
	assert.Equal(t, "WRONG_PASSWORD", remove(http.StatusUnprocessableEntity, customer, "salah", "HAPUS"))
	assert.Equal(t, "ACTIVE_BOOKINGS", remove(http.StatusConflict, customer, password, "HAPUS"))
	assert.Equal(t, "ACTIVE_BOOKINGS", remove(http.StatusConflict, owner, password, "DELETE"), "booking di space miliknya juga menahan")
	finish(t, id)

	p := decode[payoutRow](t, call(t, http.StatusCreated, http.MethodPost, "/owner/payouts", owner.Token, map[string]int64{"amount": 1000}))
	assert.Equal(t, "OPEN_PAYOUT", remove(http.StatusConflict, owner, password, "DELETE"))
	call(t, http.StatusOK, http.MethodPatch, "/admin/payouts/"+p.ID, admin.Token, map[string]string{"status": "PAID"})

	require.True(t, listed(t, s))
	remove(http.StatusOK, customer, password, "HAPUS")
	remove(http.StatusOK, owner, password, "DELETE")
	assert.False(t, listed(t, s), "space-nya tidak tampil lagi")
	for _, a := range []account{owner, customer} {
		call(t, http.StatusUnauthorized, http.MethodGet, "/users/me", a.Token, nil)
		status, _, err := send(http.MethodPost, authURL+"/api/v1/auth/refresh", "", map[string]string{"refresh_token": a.Refresh})
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, status)
		status, _, err = send(http.MethodPost, authURL+"/api/v1/auth/login", "", map[string]string{"identifier": a.User.Email, "password": password})
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, status)
		call(t, http.StatusNotFound, http.MethodPatch, "/admin/users/"+a.User.ID+"/status", admin.Token, map[string]bool{"is_active": true})
	}
	for _, u := range get[[]struct{ ID string }](t, "/admin/users", admin.Token) {
		assert.NotContains(t, []string{owner.User.ID, customer.User.ID}, u.ID)
	}
	for _, x := range get[[]payoutRow](t, "/admin/payouts?status=PAID", admin.Token) {
		if x.ID == p.ID {
			assert.Equal(t, int64(1000), x.Amount, "riwayat keuangan tetap ada")
		}
	}
	// Email lama bebas dipakai mendaftar lagi.
	status, e, err := send(http.MethodPost, authURL+"/api/v1/auth/register", "", map[string]string{
		"full_name": "Daftar Lagi", "email": customer.User.Email, "password": password, "role": "RENTER"})
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, status, e.Message)
}

func TestAnalytics(t *testing.T) {
	owner, other, customer, admin := register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER"), superadmin(t)
	type platform struct {
		Currency  string `json:"currency"`
		GMV       int64  `json:"gmv"`
		Success   int64  `json:"success"`
		Cancelled int64  `json:"cancelled"`
		Months    []struct {
			GMV int64 `json:"gmv"`
		} `json:"months"`
	}
	idr := func() platform {
		for _, p := range get[[]platform](t, "/admin/analytics", admin.Token) {
			if p.Currency == "IDR" {
				return p
			}
		}
		return platform{Months: make([]struct {
			GMV int64 `json:"gmv"`
		}, 6)}
	}
	before := idr()
	s := newSpace(t, owner, 0)
	confirmedBooking(t, customer, s, 10, 13)
	gone := confirmedBooking(t, customer, s, 14, 15)
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+gone+"/cancel", customer.Token, map[string]string{"reason": "Batal untuk uji"})

	after := idr()
	assert.Equal(t, paid(3), after.GMV-before.GMV)
	assert.Equal(t, int64(1), after.Success-before.Success)
	assert.Equal(t, int64(1), after.Cancelled-before.Cancelled)
	require.Len(t, after.Months, 6)
	assert.Equal(t, paid(3), after.Months[5].GMV-before.Months[5].GMV)

	type analytics struct {
		TotalBookings int64 `json:"total_bookings"`
		Revenue       []struct {
			ThisMonth int64 `json:"this_month"`
		} `json:"revenue"`
		Rooms []struct {
			OpenHours float64 `json:"open_hours"`
		} `json:"rooms"`
		Peak []struct {
			Hour     int   `json:"hour"`
			Bookings int64 `json:"bookings"`
		} `json:"peak_hours"`
	}
	mine := get[analytics](t, "/owner/analytics", owner.Token)
	assert.Equal(t, int64(1), mine.TotalBookings)
	assert.GreaterOrEqual(t, mine.Revenue[0].ThisMonth, share(3)) // Denda pembatalan juga milik owner.
	require.Len(t, mine.Rooms, 1)
	assert.Equal(t, float64(0), float64(int(mine.Rooms[0].OpenHours)%12), "buka 12 jam sehari")
	for _, h := range mine.Peak {
		assert.Equal(t, map[bool]int64{true: 1}[h.Hour == 10], h.Bookings, "jam %d", h.Hour)
	}
	assert.Zero(t, get[analytics](t, "/owner/analytics", other.Token).Revenue[0].ThisMonth)
	for _, token := range []string{"", customer.Token, owner.Token} {
		call(t, http.StatusNotFound, http.MethodGet, "/admin/analytics", token, nil)
	}
	call(t, http.StatusForbidden, http.MethodGet, "/owner/analytics", customer.Token, nil)
}

func TestUnduhPayoutBulanan(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, gatewayURL+"/api/v1/admin/payouts/export", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+superadmin(t).Token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode, string(body))
	assert.Contains(t, res.Header.Get("Content-Disposition"), "lockinspace-payouts-")
	assert.Contains(t, string(body), "requested_at,owner,bank")
	call(t, http.StatusNotFound, http.MethodGet, "/admin/payouts/export", register(t, "PROVIDER").Token, nil)
}
