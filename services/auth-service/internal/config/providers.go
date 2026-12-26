package config

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

// Payment dipakai auth-service untuk memeriksa rekening. Tagihan dan webhook diurus booking-service.
type Payment struct {
	Provider                        string // dummy, midtrans, xendit, atau stripe
	MidtransIrisKey, MidtransIrisURL string
}

func loadPayment(r Region, env string) (Payment, error) {
	p := Payment{MidtransIrisKey: getenv("MIDTRANS_IRIS_API_KEY")}
	var err error
	if p.Provider, err = paymentProvider(r, env); err != nil {
		return p, err
	}
	if p.Provider == "midtrans" {
		p.MidtransIrisURL = "https://app.sandbox.midtrans.com/iris"
		if getenv("MIDTRANS_PRODUCTION") == "true" {
			p.MidtransIrisURL = "https://app.midtrans.com/iris"
		}
		return p, requireFor("PAYMENT_PROVIDER=midtrans", "MIDTRANS_IRIS_API_KEY")
	}
	return p, nil
}

// OTP mengirim kode verifikasi. Email selalu lewat SMTP (MAIL_*); penyedia di sini menentukan jalur nomor telepon.
type OTP struct {
	Provider                                                            string // mock, whatsapp, atau twilio
	WhatsAppPhoneID, WhatsAppToken, WhatsAppTemplate, WhatsAppVersion string
	TemplateLocale                                                      string // kosong berarti APP_DEFAULT_LOCALE
	TwilioSID, TwilioToken, TwilioFrom                                  string
}

func loadOTP() (OTP, error) {
	o := OTP{Provider: cmp.Or(getenv("OTP_PROVIDER"), "mock"),
		WhatsAppPhoneID: getenv("WHATSAPP_PHONE_NUMBER_ID"), WhatsAppToken: getenv("WHATSAPP_ACCESS_TOKEN"),
		WhatsAppTemplate: getenv("WHATSAPP_OTP_TEMPLATE"), WhatsAppVersion: cmp.Or(getenv("WHATSAPP_API_VERSION"), "v27.0"),
		TemplateLocale: getenv("WHATSAPP_OTP_TEMPLATE_LANG"),
		TwilioSID:      getenv("TWILIO_ACCOUNT_SID"), TwilioToken: getenv("TWILIO_AUTH_TOKEN"), TwilioFrom: getenv("TWILIO_FROM_NUMBER")}
	switch o.Provider {
	case "mock":
		return o, nil
	case "whatsapp":
		return o, requireFor("OTP_PROVIDER=whatsapp", "WHATSAPP_PHONE_NUMBER_ID", "WHATSAPP_ACCESS_TOKEN", "WHATSAPP_OTP_TEMPLATE")
	case "twilio":
		return o, requireFor("OTP_PROVIDER=twilio", "TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN", "TWILIO_FROM_NUMBER")
	}
	return o, fmt.Errorf("OTP_PROVIDER harus mock, whatsapp, atau twilio")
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
// Fungsi yang sama ada di booking-service.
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
