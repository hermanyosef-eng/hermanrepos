package services

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"lockinspace/auth-service/internal/config"
)

// OTPProvider mengantar kode verifikasi. phone berisi digit dengan kode negara, tanpa "+".
type OTPProvider interface {
	// PhoneChannel adalah jalur nomor telepon: "whatsapp", "sms", atau kosong kalau tidak ada.
	PhoneChannel() string
	SendPhone(ctx context.Context, phone, code string) error
	SendEmail(ctx context.Context, to, name, code string) error
}

// NewOTPProvider memilih penyedia. Namanya sudah diperiksa config.Load.
func NewOTPProvider(c config.OTP, mail Mailer, locale string, dev bool) OTPProvider {
	text, ok := otpTexts[locale]
	if !ok {
		text = otpTexts["en"]
	}
	email := emailOTP{mail, text}
	switch c.Provider {
	case "whatsapp":
		return whatsAppOTP{email, "https://graph.facebook.com/" + c.WhatsAppVersion, c, cmp.Or(c.TemplateLocale, locale)}
	case "twilio":
		return twilioOTP{email, "https://api.twilio.com", c}
	}
	return mockOTP{email, dev}
}

type otpText struct{ subject, email, sms string }

var otpTexts = map[string]otpText{
	"id": {"Kode verifikasi LockinSpace",
		"Halo %s,\n\nKode verifikasi kamu: %s\n\nBerlaku 5 menit. Jangan berikan kode ini ke siapa pun, termasuk yang mengaku dari LockinSpace.\n",
		"Kode verifikasi LockinSpace: %s. Berlaku 5 menit. Jangan berikan ke siapa pun."},
	"en": {"Your LockinSpace verification code",
		"Hi %s,\n\nYour verification code: %s\n\nIt expires in 5 minutes. Never share it with anyone, even someone claiming to be from LockinSpace.\n",
		"Your LockinSpace code is %s. It expires in 5 minutes. Never share it."},
	"ja": {"LockinSpaceの確認コード",
		"%s様\n\n確認コード：%s\n\n有効期限は5分です。LockinSpaceを名乗る人も含め、誰にも教えないでください。\n",
		"LockinSpaceの確認コード：%s（5分間有効）。誰にも教えないでください。"},
}

// emailOTP dipakai semua penyedia.
type emailOTP struct {
	mail Mailer
	text otpText
}

func (e emailOTP) SendEmail(_ context.Context, to, name, code string) error {
	return e.mail.SendText(to, e.text.subject, fmt.Sprintf(e.text.email, name, code))
}

// mockOTP tidak mengirim apa pun ke nomor telepon; kodenya dicatat di log development. Di luar development kanal ini ditutup.
type mockOTP struct {
	emailOTP
	dev bool
}

func (m mockOTP) PhoneChannel() string {
	if m.dev {
		return "whatsapp"
	}
	return ""
}

func (m mockOTP) SendPhone(_ context.Context, phone, _ string) error {
	slog.Info("WhatsApp simulasi, tidak ada pesan yang benar-benar dikirim", "nomor", phone)
	return nil
}

// whatsAppOTP memakai WhatsApp Cloud API dengan template kategori authentication (tombol salin kode).
// https://developers.facebook.com/docs/whatsapp/business-management-api/authentication-templates
type whatsAppOTP struct {
	emailOTP
	baseURL string
	cfg     config.OTP
	lang    string
}

func (whatsAppOTP) PhoneChannel() string { return "whatsapp" }

func (w whatsAppOTP) SendPhone(ctx context.Context, phone, code string) error {
	type m = map[string]any
	value := []m{{"type": "text", "text": code}}
	body, err := json.Marshal(m{
		"messaging_product": "whatsapp", "recipient_type": "individual", "to": phone, "type": "template",
		"template": m{"name": w.cfg.WhatsAppTemplate, "language": m{"code": w.lang}, "components": []m{
			{"type": "body", "parameters": value},
			{"type": "button", "sub_type": "url", "index": "0", "parameters": value},
		}},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.baseURL+"/"+w.cfg.WhatsAppPhoneID+"/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+w.cfg.WhatsAppToken)
	req.Header.Set("Content-Type", "application/json")
	return deliver(req, "WhatsApp")
}

// twilioOTP mengirim SMS: https://www.twilio.com/docs/messaging/api/message-resource
type twilioOTP struct {
	emailOTP
	baseURL string
	cfg     config.OTP
}

func (twilioOTP) PhoneChannel() string { return "sms" }

func (t twilioOTP) SendPhone(ctx context.Context, phone, code string) error {
	form := url.Values{"To": {"+" + phone}, "From": {t.cfg.TwilioFrom}, "Body": {fmt.Sprintf(t.text.sms, code)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		t.baseURL+"/2010-04-01/Accounts/"+t.cfg.TwilioSID+"/Messages.json", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.SetBasicAuth(t.cfg.TwilioSID, t.cfg.TwilioToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return deliver(req, "Twilio")
}

// deliver menganggap semua status di luar 2xx gagal. Isi balasannya tidak dicatat karena bisa memuat nomor telepon.
func deliver(req *http.Request, name string) error {
	res, err := providerClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s tidak bisa dihubungi: %w", name, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		var out struct {
			Code  int `json:"code"` // Twilio
			Error struct {
				Code int `json:"code"` // WhatsApp
			} `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&out)
		return fmt.Errorf("%s membalas %s (kode %d)", name, res.Status, max(out.Code, out.Error.Code))
	}
	return nil
}
