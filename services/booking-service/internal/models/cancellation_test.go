package models

import "testing"

func TestNewCancellation(t *testing.T) {
	b := Booking{ID: "b", RenterID: "c"}
	for _, c := range []struct {
		role   string
		active bool
		want   string
	}{
		{RoleCustomer, true, CancelPendingOwner},
		{RoleCustomer, false, CancelPendingAdmin},
		{RoleSpaceowner, true, CancelPendingCustomer},
		{RoleSpaceowner, false, CancelPendingAdmin},
	} {
		got := NewCancellation(b, "x", c.role, "alasan", c.active)
		if got.Status != c.want {
			t.Errorf("%s, lawan aktif %v: dapat %s", c.role, c.active, got.Status)
		}
		if (got.CustomerApproved != nil) != (c.role == RoleCustomer) || (got.OwnerApproved != nil) != (c.role == RoleSpaceowner) {
			t.Errorf("%s: hanya pengaju yang boleh tercatat setuju", c.role)
		}
	}
}

func TestResponder(t *testing.T) {
	for _, c := range []struct{ status, actor, role, want string }{
		{CancelPendingOwner, "owner", RoleSpaceowner, RoleSpaceowner},
		{CancelPendingOwner, "owner", "superadmin", RoleSpaceowner}, // admin yang memiliki space
		{CancelPendingOwner, "cust", RoleCustomer, ""},              // pengaju tidak boleh menyetujui sendiri
		{CancelPendingOwner, "lain", "superadmin", ""},
		{CancelPendingCustomer, "cust", RoleCustomer, RoleCustomer},
		{CancelPendingCustomer, "owner", RoleSpaceowner, ""},
		{CancelPendingAdmin, "lain", "co_admin", "admin"},
		{CancelPendingAdmin, "owner", RoleSpaceowner, ""},
		{CancelApproved, "lain", "superadmin", ""},
	} {
		got := Cancellation{Status: c.status}.Responder(c.actor, c.role, "cust", "owner")
		if got != c.want {
			t.Errorf("%+v: dapat %q", c, got)
		}
	}
}
