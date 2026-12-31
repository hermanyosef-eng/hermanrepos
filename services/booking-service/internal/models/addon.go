package models

import "time"

const maxAddonQty = 99

// SpaceAddon adalah item yang ditawarkan space, dikirim space-service bersama aturan space-nya.
type SpaceAddon struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Type       string    `json:"addon_type"` // rent atau buy
	Unit       string    `json:"pricing_unit"`
	Currency   string    `json:"currency"`
	Price      int64     `json:"price"`
	PayAtVenue bool      `json:"pay_at_venue"`
	StockQty   *int      `json:"stock_qty"` // nil berarti tanpa batas
	StockSetAt time.Time `json:"stock_set_at"`
}

// AddonChoice adalah pilihan customer. Harga tidak pernah diterima dari client.
type AddonChoice struct {
	ID       string `json:"addon_id" binding:"required,uuid"`
	Quantity int    `json:"quantity" binding:"min=1,max=99"`
}

// AddonLine adalah satu item di booking, dengan nama dan harga saat dipesan.
type AddonLine struct {
	AddonID   string `json:"addon_id"`
	Name      string `json:"name"`
	Type      string `json:"addon_type"`
	Unit      string `json:"pricing_unit"`
	UnitPrice int64  `json:"unit_price"`
	Quantity  int    `json:"quantity"`
	Amount    int64  `json:"amount"` // 0 untuk item hadiah voucher

	StockQty   *int      `json:"-"`
	StockSetAt time.Time `json:"-"`
}

var (
	ErrAddonUnavailable = VoucherError{"ADDON_UNAVAILABLE", "Item tambahan ini tidak tersedia di space ini"}
	ErrAddonStock       = VoucherError{"ADDON_STOCK", "Stok item tambahan tidak cukup untuk jadwal ini"}
)

func (a SpaceAddon) line(quantity int, amount int64) AddonLine {
	return AddonLine{AddonID: a.ID, Name: a.Name, Type: a.Type, Unit: a.Unit, UnitPrice: a.Price, Quantity: quantity, Amount: amount,
		StockQty: a.StockQty, StockSetAt: a.StockSetAt}
}

// orderable: item bayar di lokasi hanya daftar menu, jadi tidak bisa dipesan lewat sistem.
func orderable(offered []SpaceAddon, id, currency string) (SpaceAddon, bool) {
	for _, a := range offered {
		if a.ID == id && !a.PayAtVenue && a.Currency == currency {
			return a, true
		}
	}
	return SpaceAddon{}, false
}

// AddonLines menghitung pesanan dari daftar space. Harga per jam dikali lama sewa; harga per booking selalu satu.
func AddonLines(offered []SpaceAddon, choices []AddonChoice, currency string, hours int) ([]AddonLine, error) {
	var out []AddonLine
	seen := map[string]bool{}
	for _, c := range choices {
		a, ok := orderable(offered, c.ID, currency)
		if !ok || seen[c.ID] || c.Quantity < 1 || c.Quantity > maxAddonQty || a.Unit == "per_booking" && c.Quantity != 1 {
			return nil, ErrAddonUnavailable
		}
		seen[c.ID] = true
		amount := a.Price * int64(c.Quantity)
		if a.Unit == "per_hour" {
			amount *= int64(hours)
		}
		out = append(out, a.line(c.Quantity, amount))
	}
	return out, nil
}

// FreeLine menambahkan item hadiah voucher. Kalau customer sudah memesannya, satu di antaranya menjadi gratis.
func FreeLine(lines []AddonLine, offered []SpaceAddon, id, currency string) ([]AddonLine, error) {
	a, ok := orderable(offered, id, currency)
	if !ok {
		return nil, ErrAddonUnavailable
	}
	for i := range lines {
		if lines[i].AddonID == id {
			lines[i].Amount -= lines[i].Amount / int64(lines[i].Quantity)
			return lines, nil
		}
	}
	return append(lines, a.line(1, 0)), nil
}

func AddonTotal(lines []AddonLine) (sum int64) {
	for _, l := range lines {
		sum += l.Amount
	}
	return sum
}
