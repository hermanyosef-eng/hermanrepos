package config

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

// Payment dipakai untuk membuat tagihan dan memeriksa webhook-nya.
type Payment struct {
	Provider                             string // dummy, midtrans, xendit, atau stripe
	MidtransServerKey, MidtransSnapURL   string
	XenditSecretKey, XenditCallbackToken string
	StripeSecretKey, StripeWebhookSecret string
}

func loadPayment(r Region, env string) (Payment, error) {
	p := Payment{
		MidtransServerKey: getenv("MIDTRANS_SERVER_KEY"), MidtransSnapURL: "https://app.sandbox.midtrans.com",
		XenditSecretKey: getenv("XENDIT_SECRET_KEY"), XenditCallbackToken: getenv("XENDIT_CALLBACK_TOKEN"),
		StripeSecretKey: getenv("STRIPE_SECRET_KEY"), StripeWebhookSecret: getenv("STRIPE_WEBHOOK_SECRET"),
	}
	if getenv("MIDTRANS_PRODUCTION") == "true" {
		p.MidtransSnapURL = "https://app.midtrans.com"
	}
	var err error
	if p.Provider, err = paymentProvider(r, env); err != nil {
		return p, err
	}
	switch p.Provider {
	case "midtrans":
		err = requireFor("PAYMENT_PROVIDER=midtrans", "MIDTRANS_SERVER_KEY")
	case "xendit":
		err = requireFor("PAYMENT_PROVIDER=xendit", "XENDIT_SECRET_KEY", "XENDIT_CALLBACK_TOKEN")
	case "stripe":
		err = requireFor("PAYMENT_PROVIDER=stripe", "STRIPE_SECRET_KEY", "STRIPE_WEBHOOK_SECRET")
	default:
		err = requireFor("PAYMENT_PROVIDER=dummy", "PAYMENT_GATEWAY_URL", "PUBLIC_PAYMENT_URL", "PAYMENT_WEBHOOK_SECRET")
	}
	return p, err
}

func getenv(key string) string { return strings.TrimSpace(os.Getenv(key)) }

// requireFor menolak kunci yang kosong atau masih contoh dari template env.
func requireFor(why string, keys ...string) error {
	for _, k := range keys {
		if v := getenv(k); v == "" || strings.HasPrefix(v, "your_") {
			return fmt.Errorf("%s wajib diisi untuk %s", k, why)
		}
	}
	return nil
}

// paymentProvider membaca PAYMENT_PROVIDER dan memastikan penyedianya melayani semua mata uang deployment ini.
// Fungsi yang sama ada di auth-service.
func paymentProvider(r Region, env string) (string, error) {
	name := cmp.Or(getenv("PAYMENT_PROVIDER"), "dummy")
	switch name {
	case "dummy":
		if env == "production" {
			return name, fmt.Errorf("PAYMENT_PROVIDER=dummy hanya simulasi dan ditolak saat APP_ENV=production; pilih midtrans, xendit, atau stripe")
		}
	case "stripe":
	case "midtrans", "xendit": // Adapternya hanya menangani tagihan rupiah.
		if slices.ContainsFunc(r.Enabled(), func(c Country) bool { return c.Currency != "IDR" }) {
			return name, fmt.Errorf("PAYMENT_PROVIDER=%s hanya untuk rupiah (APP_COUNTRY=ID, mode regional); pakai stripe untuk negara lain", name)
		}
	default:
		return name, fmt.Errorf("PAYMENT_PROVIDER harus dummy, midtrans, xendit, atau stripe")
	}
	return name, nil
}
