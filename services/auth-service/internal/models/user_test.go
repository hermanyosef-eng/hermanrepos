package models

import "testing"

func TestRegisterInputNormalize(t *testing.T) {
	valid := RegisterInput{FullName: " Raka ", Username: " Raka_01 ", Email: " Raka@Mail.com ", Password: "rahasia123", Role: RoleCustomer}
	if errs := valid.Normalize(); len(errs) != 0 || valid.Email != "raka@mail.com" || valid.FullName != "Raka" || valid.Username != "raka_01" {
		t.Fatalf("input valid ditolak: %v %+v", errs, valid)
	}
	for name, in := range map[string]RegisterInput{
		"admin":          {FullName: "Raka", Email: "a@b.co", Password: "rahasia123", Role: RoleSuperadmin},
		"email":          {FullName: "Raka", Email: "Raka <a@b.co>", Password: "rahasia123", Role: RoleCustomer},
		"username":       {FullName: "Raka", Username: "raka@x", Email: "a@b.co", Password: "rahasia123", Role: RoleCustomer},
		"password pendek": {FullName: "Raka", Email: "a@b.co", Password: "pendek", Role: RoleCustomer},
	} {
		if errs := in.Normalize(); len(errs) != 1 {
			t.Errorf("%s: harus tepat 1 error, dapat %v", name, errs)
		}
	}
}

func TestRegisterRoleLama(t *testing.T) {
	in := RegisterInput{FullName: "Raka Pratama", OwnerDisplayName: " Studio  Ruang Kreatif ", Email: "a@b.co", Password: "rahasia123", Role: "PROVIDER"}
	if errs := in.Normalize(); len(errs) != 0 || in.Role != RoleCustomer || !in.IsSpaceowner {
		t.Fatalf("PROVIDER harus menjadi customer yang juga space owner: %v %+v", errs, in)
	}
	if in.FullName != "Raka Pratama" || in.OwnerDisplayName != "Studio Ruang Kreatif" {
		t.Fatalf("nama asli dan nama toko tertukar: %+v", in)
	}
	if in.RegisteredCountry != "ID" {
		t.Fatalf("negara bawaan harus ID, dapat %q", in.RegisteredCountry)
	}
	in.RegisteredCountry, in.Role = "US", "PROVIDER"
	if errs := in.Normalize(); len(errs) != 1 {
		t.Fatalf("negara di luar daftar harus ditolak: %v", errs)
	}
	for _, brand := range []string{"", "A", "<b>Studio</b>", "LockinSpace Official"} {
		in := RegisterInput{FullName: "Raka", OwnerDisplayName: brand, Email: "a@b.co", Password: "rahasia123", Role: "PROVIDER"}
		if errs := in.Normalize(); len(errs) != 1 {
			t.Errorf("nama toko %q harus ditolak dengan 1 alasan: %v", brand, errs)
		}
	}
	renter := RegisterInput{FullName: "Raka", OwnerDisplayName: "Studio", Email: "a@b.co", Password: "rahasia123", Role: "RENTER"}
	if errs := renter.Normalize(); len(errs) != 0 || renter.IsSpaceowner || renter.OwnerDisplayName != "" {
		t.Errorf("RENTER tidak punya nama toko: %v %+v", errs, renter)
	}
}

func TestCanManage(t *testing.T) {
	user := func(id, role string) User { return User{ID: id, Role: role, IsActive: true} }
	super, co := user("1", RoleSuperadmin), user("2", RoleCoAdmin)
	inactive := super
	inactive.IsActive = false
	for name, c := range map[string]struct {
		actor, target User
		want          bool
	}{
		"superadmin ke co_admin":    {super, co, true},
		"co_admin ke superadmin":    {co, super, false},
		"co_admin ke co_admin lain": {co, user("3", RoleCoAdmin), false},
		"co_admin ke diri sendiri":  {co, co, true},
		"co_admin ke spaceowner":    {co, user("4", RoleSpaceowner), true},
		"customer ke customer":      {user("5", RoleCustomer), user("6", RoleCustomer), false},
		"superadmin yang nonaktif":  {inactive, co, false},
	} {
		if got := c.actor.CanManage(c.target); got != c.want {
			t.Errorf("%s: dapat %v", name, got)
		}
	}
}
