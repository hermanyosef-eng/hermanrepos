package models

import "testing"

func TestPromoOfHanyaSpaceYangMenerima(t *testing.T) {
	limit, only := int32(10), "s1"
	spaces := map[string][]PromoSpace{
		"o1": {{ID: "s1", Currency: "IDR"}, {ID: "s2", Currency: "IDR"}, {ID: "s3", Currency: "SGD"}},
		"o2": {{ID: "s4", Currency: "IDR"}},
	}
	v := Voucher{VoucherInput: VoucherInput{Currency: "IDR", UsageLimit: &limit}, UsedCount: 12}
	if p := PromoOf(v, []string{"o1"}, spaces); len(p.Spaces) != 2 || *p.Remaining != 0 {
		t.Fatalf("semua space owner dengan mata uang sama: %+v", p)
	}
	v.SpaceID = &only
	if p := PromoOf(v, []string{"o1"}, spaces); len(p.Spaces) != 1 || p.Spaces[0].ID != "s1" {
		t.Fatalf("voucher satu space: %+v", p.Spaces)
	}
	if p := PromoOf(v, nil, spaces); len(p.Spaces) != 0 {
		t.Fatalf("tanpa owner tidak ada space: %+v", p.Spaces)
	}
}
