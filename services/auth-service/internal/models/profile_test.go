package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestProfileInputNormalize(t *testing.T) {
	p := func(s string) *string { return &s }
	in := ProfileInput{Name: p(" Raka "), Email: p(" Raka@Mail.com "), Phone: p("+62 812-3456-7890"), Location: p("")}
	if errs := in.Normalize(); len(errs) != 0 || *in.Name != "Raka" || *in.Email != "raka@mail.com" {
		t.Fatalf("input valid ditolak: %v", errs)
	}
	if errs := (&ProfileInput{}).Normalize(); len(errs) != 0 {
		t.Fatalf("input kosong berarti tidak ada perubahan: %v", errs)
	}
	bad := ProfileInput{Name: p(" "), Email: p("x"), Phone: p("abc"), Location: p(strings.Repeat("a", 121))}
	if errs := bad.Normalize(); len(errs) != 4 {
		t.Fatalf("harus 4 error, dapat %v", errs)
	}
}

func TestProfileTanpaHash(t *testing.T) {
	raw, _ := json.Marshal(User{PasswordHash: "rahasia", Role: RoleSpaceowner}.Profile())
	if s := string(raw); strings.Contains(s, "rahasia") || !strings.Contains(s, `"role":"spaceowner"`) {
		t.Fatalf("isi profil salah: %s", s)
	}
}

func TestAdminUserInputNormalize(t *testing.T) {
	p := func(s string) *string { return &s }
	in := AdminUserInput{Username: p(" Raka_1 "), Role: p("spaceowner")}
	if errs := in.Normalize(); len(errs) != 0 || *in.Username != "raka_1" || *in.Role != RoleSpaceowner {
		t.Fatalf("input valid ditolak: %v", errs)
	}
	bad := AdminUserInput{Username: p("a@b"), Role: p("RENTER")}
	if errs := bad.Normalize(); len(errs) != 2 {
		t.Fatalf("harus 2 error, dapat %v", errs)
	}
}
