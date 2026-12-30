package config

// File ini sama persis di auth-service, space-service, dan booking-service (dijaga TestRegionSamaDiSemuaService).
// Menambah negara: tambahkan satu entri di Countries, daftar banknya di auth-service/internal/db/schema.sql,
// dan teks label alamatnya di frontend/messages.

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	// ModeRegional: instance hanya melayani negara APP_COUNTRY.
	ModeRegional = "regional"
	// ModeGlobal: satu instance melayani semua negara di Countries, dan pengunjung disaring dengan Geo-IP.
	ModeGlobal = "global"
)

// Region adalah wilayah satu deployment, dibaca dari env APP_*.
type Region struct {
	Country       string `json:"country"`
	Currency      string `json:"currency"`
	PhonePrefix   string `json:"phone_prefix"`
	DefaultLocale string `json:"default_locale"`
	Mode          string `json:"deployment_mode"`
	// Timezone menentukan "hari ini" dan "bulan ini" untuk hal yang tidak terikat satu space. Space memakai zona waktunya sendiri.
	Timezone string `json:"-"`
}

// Country berisi semua aturan yang berbeda per negara.
type Country struct {
	Code        string      `json:"code"`
	Currency    string      `json:"currency"`
	Phone       Phone       `json:"phone"`
	Address     Address     `json:"address"`
	Documents   []Document  `json:"kyc_documents"` // yang pertama menjadi pilihan awal
	Timezones   []Timezone  `json:"timezones"`     // yang pertama dipakai kalau pengirim tidak memilih
	BankAccount BankAccount `json:"bank_account"`
	// CustomerAdminFee ditagihkan ke customer untuk setiap booking, dalam satuan utuh mata uangnya. TaxRate adalah pecahan: 0.11 = 11%.
	// Keduanya bisa ditimpa env, misalnya CUSTOMER_ADMIN_FEE_ID dan TAX_RATE_ID.
	CustomerAdminFee int64   `json:"customer_admin_fee"`
	TaxRate          float64 `json:"tax_rate"`

	Locale      string      `json:"-"` // bahasa awal kalau APP_DEFAULT_LOCALE kosong
}

// Phone: Min dan Max adalah jumlah digit setelah kode negara.
type Phone struct {
	Prefix  string `json:"prefix"`
	Min     int    `json:"min_digits"`
	Max     int    `json:"max_digits"`
	Example string `json:"example"`
}

type Address struct {
	Fields       []AddressField `json:"fields"` // sesuai urutan di formulir
	PostalDigits int            `json:"-"`
}

// AddressField: Name sama dengan field di POST /provider/spaces.
type AddressField struct {
	Name     string          `json:"name"`
	Required bool            `json:"required"`
	MaxLen   int             `json:"max_length"`
	Pattern  string          `json:"pattern,omitempty"`
	Example  string          `json:"example,omitempty"`
	Options  []AddressOption `json:"options,omitempty"` // kosong berarti ditulis bebas
}

// AddressOption adalah state atau provinsi beserta zona waktu ibu kotanya.
type AddressOption struct {
	Value    string `json:"value"`
	Timezone string `json:"timezone"`
}

type Timezone struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Document adalah bentuk nomor satu jenis dokumen identitas. Rule adalah kalimat kalau nomornya salah.
type Document struct {
	Type    string `json:"type"`
	Min     int    `json:"min"`
	Max     int    `json:"max"`
	Digits  bool   `json:"digits"` // false berarti huruf dan angka
	Example string `json:"example"`
	Rule    string `json:"-"`
}

type BankAccount struct {
	Min int `json:"min_digits"`
	Max int `json:"max_digits"`
}

var (
	passport = Document{"PASSPORT", 6, 9, false, "A1234567", "Nomor paspor harus 6 sampai 9 huruf atau angka"}
	auRule   = "Nomor dokumen harus 6 sampai 12 huruf atau angka"
	jpRule   = "Nomor dokumen harus 12 digit angka"
)

func text(name string, max int) AddressField { return AddressField{Name: name, Required: true, MaxLen: max} }

func postal(pattern, example string) AddressField {
	return AddressField{Name: "postal_code", Required: true, MaxLen: 12, Pattern: pattern, Example: example}
}

var poBox = AddressField{Name: "po_box", MaxLen: 64}

// Countries adalah Region Config Map, urut sesuai tampilannya di mode global.
var Countries = []Country{
	{
		Code: "ID", Currency: "IDR", Locale: "id",
		CustomerAdminFee: 5000, TaxRate: 0.11, // PPN
		Phone: Phone{"+62", 8, 13, "0812 3456 7890"},
		Address: Address{PostalDigits: 5, Fields: []AddressField{
			text("province_state", 120), text("regency_district", 120), text("subdistrict", 120), text("address", 500),
			postal(`\d{5}`, "40132"), poBox,
		}},
		Documents: []Document{{"KTP", 16, 16, true, "3201010101900001", "NIK harus 16 digit angka"}, passport},
		Timezones: []Timezone{{"Asia/Jakarta", "WIB"}, {"Asia/Makassar", "WITA"}, {"Asia/Jayapura", "WIT"}},
		BankAccount: BankAccount{8, 16},
	},
	{
		Code: "AU", Currency: "AUD", Locale: "en",
		CustomerAdminFee: 2, TaxRate: 0.10, // GST
		Phone: Phone{"+61", 8, 10, "0412 345 678"},
		Address: Address{PostalDigits: 4, Fields: []AddressField{
			{Name: "province_state", Required: true, MaxLen: 120, Options: []AddressOption{
				{"NSW", "Australia/Sydney"}, {"VIC", "Australia/Melbourne"}, {"QLD", "Australia/Brisbane"}, {"WA", "Australia/Perth"},
				{"SA", "Australia/Adelaide"}, {"TAS", "Australia/Hobart"}, {"ACT", "Australia/Sydney"}, {"NT", "Australia/Darwin"},
			}},
			text("regency_district", 120), text("address", 500), postal(`\d{4}`, "2042"), poBox,
		}},
		Documents: []Document{{"DRIVER_LICENSE", 6, 12, false, "12345678", auRule}, passport, {"PHOTO_ID", 6, 12, false, "12345678", auRule}},
		// Nama kota, karena singkatan zonanya berganti saat daylight saving.
		Timezones: []Timezone{{"Australia/Sydney", "Sydney"}, {"Australia/Melbourne", "Melbourne"}, {"Australia/Brisbane", "Brisbane"},
			{"Australia/Adelaide", "Adelaide"}, {"Australia/Darwin", "Darwin"}, {"Australia/Perth", "Perth"}, {"Australia/Hobart", "Hobart"}},
		BankAccount: BankAccount{11, 16}, // BSB 6 digit lalu nomor rekening 5 sampai 10 digit
	},
	{
		Code: "JP", Currency: "JPY", Locale: "ja",
		CustomerAdminFee: 200, TaxRate: 0.10, // Consumption Tax
		Phone: Phone{"+81", 9, 11, "090 1234 5678"},
		Address: Address{PostalDigits: 7, Fields: []AddressField{
			text("province_state", 120), text("regency_district", 120), text("address", 500),
			postal(`〒?\s?\d{3}-?\d{4}`, "150-0001"), poBox,
		}},
		Documents: []Document{{"MY_NUMBER", 12, 12, true, "123456789012", jpRule}, {"DRIVER_LICENSE", 12, 12, true, "123456789012", jpRule},
			{"RESIDENCE_CARD", 12, 12, false, "AB12345678CD", "Nomor kartu residen harus 12 huruf atau angka"}, passport},
		Timezones:   []Timezone{{"Asia/Tokyo", "JST"}},
		BankAccount: BankAccount{10, 10}, // kode cabang 3 digit lalu nomor rekening 7 digit
	},
	{
		Code: "MY", Currency: "MYR", Locale: "ms",
		CustomerAdminFee: 2, TaxRate: 0.08, // Service Tax (SST)
		Phone: Phone{"+60", 9, 10, "012 345 6789"},
		Address: Address{PostalDigits: 5, Fields: []AddressField{
			{Name: "province_state", Required: true, MaxLen: 120, Options: []AddressOption{
				{"Johor", "Asia/Kuala_Lumpur"}, {"Kedah", "Asia/Kuala_Lumpur"}, {"Kelantan", "Asia/Kuala_Lumpur"}, {"Melaka", "Asia/Kuala_Lumpur"},
				{"Negeri Sembilan", "Asia/Kuala_Lumpur"}, {"Pahang", "Asia/Kuala_Lumpur"}, {"Pulau Pinang", "Asia/Kuala_Lumpur"}, {"Perak", "Asia/Kuala_Lumpur"},
				{"Perlis", "Asia/Kuala_Lumpur"}, {"Selangor", "Asia/Kuala_Lumpur"}, {"Terengganu", "Asia/Kuala_Lumpur"}, {"Sabah", "Asia/Kuching"},
				{"Sarawak", "Asia/Kuching"}, {"Kuala Lumpur", "Asia/Kuala_Lumpur"}, {"Labuan", "Asia/Kuching"}, {"Putrajaya", "Asia/Kuala_Lumpur"},
			}},
			text("regency_district", 120), text("address", 500), postal(`\d{5}`, "50450"), poBox,
		}},
		Documents:   []Document{{"MYKAD", 12, 12, true, "900101145678", "Nomor MyKad harus 12 digit angka"}, passport},
		Timezones:   []Timezone{{"Asia/Kuala_Lumpur", "MYT"}, {"Asia/Kuching", "Kuching"}},
		BankAccount: BankAccount{8, 16},
	},
	{
		Code: "SG", Currency: "SGD", Locale: "en",
		CustomerAdminFee: 2, TaxRate: 0.09, // GST
		Phone:       Phone{"+65", 8, 8, "8123 4567"},
		Address:     Address{PostalDigits: 6, Fields: []AddressField{text("regency_district", 120), text("address", 500), postal(`\d{6}`, "168732"), poBox}},
		Documents:   []Document{{"NRIC", 9, 9, false, "S1234567D", "Nomor NRIC atau FIN harus 9 huruf atau angka"}, passport},
		Timezones:   []Timezone{{"Asia/Singapore", "SGT"}},
		BankAccount: BankAccount{7, 16},
	},
}

// shipped adalah nilai bawaan Countries sebelum ditimpa env.
var shipped = slices.Clone(Countries)

// loadFees mengisi biaya admin dan pajak tiap negara dari env, atau dari nilai bawaannya.
func loadFees() error {
	for i, c := range shipped {
		fee, tax := c.CustomerAdminFee, c.TaxRate
		var err error
		if v := strings.TrimSpace(os.Getenv("CUSTOMER_ADMIN_FEE_" + c.Code)); v != "" {
			if fee, err = strconv.ParseInt(v, 10, 64); err != nil || fee < 0 || fee > 1e9 {
				return fmt.Errorf("CUSTOMER_ADMIN_FEE_%s harus bilangan bulat dari 0, dalam %s", c.Code, c.Currency)
			}
		}
		if v := strings.TrimSpace(os.Getenv("TAX_RATE_" + c.Code)); v != "" {
			if tax, err = strconv.ParseFloat(v, 64); err != nil || !(tax >= 0 && tax < 1) {
				return fmt.Errorf("TAX_RATE_%s harus pecahan dari 0 sampai di bawah 1, misalnya 0.11 untuk 11%%", c.Code)
			}
		}
		Countries[i].CustomerAdminFee, Countries[i].TaxRate = fee, tax
	}
	return nil
}

// locales sama dengan LOCALES di frontend/src/i18n/config.ts.
var locales = []string{"id", "en", "ms", "ja", "zh", "zh-TW", "fr", "de", "ar"}

// CountryByCode mencari di semua negara yang dikenal, termasuk yang tidak dilayani deployment ini.
func CountryByCode(code string) (Country, bool) {
	i := slices.IndexFunc(Countries, func(c Country) bool { return c.Code == code })
	if i < 0 {
		return Country{}, false
	}
	return Countries[i], true
}

// CountryByCurrency mencari negara pemilik mata uang.
func CountryByCurrency(currency string) (Country, bool) {
	i := slices.IndexFunc(Countries, func(c Country) bool { return c.Currency == currency })
	if i < 0 {
		return Country{}, false
	}
	return Countries[i], true
}

// LoadRegion membaca APP_COUNTRY, APP_CURRENCY, APP_PHONE_PREFIX, APP_DEFAULT_LOCALE, APP_TIMEZONE, dan APP_DEPLOYMENT_MODE.
// Yang kosong mengikuti negaranya. Mata uang atau awalan telepon dari negara lain ditolak, supaya salah isi ketahuan saat start.
func LoadRegion() (Region, error) {
	env := func(key, fallback string) string { return cmp.Or(strings.TrimSpace(os.Getenv(key)), fallback) }
	code := strings.ToUpper(env("APP_COUNTRY", "ID"))
	c, ok := CountryByCode(code)
	if !ok {
		return Region{}, fmt.Errorf("APP_COUNTRY %q belum didukung; pilih ID, AU, JP, MY, atau SG", code)
	}
	r := Region{Country: code, Currency: strings.ToUpper(env("APP_CURRENCY", c.Currency)), PhonePrefix: env("APP_PHONE_PREFIX", c.Phone.Prefix),
		DefaultLocale: env("APP_DEFAULT_LOCALE", c.Locale), Mode: env("APP_DEPLOYMENT_MODE", ModeRegional),
		Timezone: env("APP_TIMEZONE", c.Timezones[0].Value)}
	switch {
	case r.Currency != c.Currency:
		return r, fmt.Errorf("APP_CURRENCY harus %s untuk APP_COUNTRY=%s", c.Currency, code)
	case r.PhonePrefix != c.Phone.Prefix:
		return r, fmt.Errorf("APP_PHONE_PREFIX harus %s untuk APP_COUNTRY=%s", c.Phone.Prefix, code)
	case !slices.Contains(locales, r.DefaultLocale):
		return r, fmt.Errorf("APP_DEFAULT_LOCALE harus salah satu dari %s", strings.Join(locales, ", "))
	case !slices.ContainsFunc(c.Timezones, func(z Timezone) bool { return z.Value == r.Timezone }):
		return r, fmt.Errorf("APP_TIMEZONE harus salah satu zona waktu %s, misalnya %s", code, c.Timezones[0].Value)
	case r.Mode != ModeRegional && r.Mode != ModeGlobal:
		return r, fmt.Errorf("APP_DEPLOYMENT_MODE harus regional atau global")
	}
	return r, loadFees()
}

// Enabled adalah negara yang dilayani deployment ini, dimulai dari negaranya sendiri.
func (r Region) Enabled() []Country {
	home, _ := CountryByCode(r.Country)
	out := []Country{home}
	if r.Mode == ModeGlobal {
		for _, c := range Countries {
			if c.Code != r.Country {
				out = append(out, c)
			}
		}
	}
	return out
}

// EnabledCodes menuliskan Enabled untuk pesan error, misalnya "ID, AU, JP".
func (r Region) EnabledCodes() string {
	var codes []string
	for _, c := range r.Enabled() {
		codes = append(codes, c.Code)
	}
	return strings.Join(codes, ", ")
}

// Allows: negara ini dilayani deployment ini.
func (r Region) Allows(code string) bool {
	return slices.ContainsFunc(r.Enabled(), func(c Country) bool { return c.Code == code })
}
