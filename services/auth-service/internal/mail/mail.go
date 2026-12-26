// Package mail mengirim email lewat SMTP (Mailhog saat development).
package mail

import (
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	netmail "net/mail"
	"net/smtp"
	"strings"
	"time"

	"lockinspace/auth-service/internal/config"
)

type Sender struct{ cfg config.Mail }

func NewSender(cfg config.Mail) *Sender { return &Sender{cfg} }

func (s *Sender) SendVerification(to, name, link string) error {
	body := fmt.Sprintf("Halo %s,\r\n\r\nKonfirmasi email kamu lewat link ini (berlaku 24 jam):\r\n%s\r\n\r\n"+
		"Kalau kamu tidak merasa mendaftar di LockinSpace, abaikan email ini.\r\n", name, link)
	return s.send(to, "Konfirmasi email LockinSpace kamu", body)
}

func (s *Sender) SendInvitation(to, inviter, link string) error {
	body := fmt.Sprintf("Halo,\r\n\r\n%s mengundang kamu menjadi co-admin LockinSpace.\r\n"+
		"Buat akunmu lewat link ini (berlaku 72 jam):\r\n%s\r\n\r\nKalau kamu tidak mengenal pengundangnya, abaikan email ini.\r\n", inviter, link)
	return s.send(to, "Undangan menjadi co-admin LockinSpace", body)
}

// SendNotification mengirim pesan teks biasa. Baris baru di body boleh memakai \n.
func (s *Sender) SendNotification(to, name, subject, body string) error {
	return s.SendText(to, subject, fmt.Sprintf("Halo %s,\n\n%s\n", name, body))
}

// SendText mengirim body apa adanya, tanpa sapaan.
func (s *Sender) SendText(to, subject, body string) error {
	return s.send(to, subject, strings.ReplaceAll(body, "\n", "\r\n"))
}

func (s *Sender) send(to, subject, body string) error {
	addr := net.JoinHostPort(s.cfg.Host, s.cfg.Port)
	tlsCfg := &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12}
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	if s.cfg.Encryption == "ssl" {
		conn = tls.Client(conn, tlsCfg)
	}
	c, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return err
	}
	defer c.Close()
	if s.cfg.Encryption == "tls" {
		if err := c.StartTLS(tlsCfg); err != nil {
			return err
		}
	}
	if s.cfg.Username != "" {
		if err := c.Auth(smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(s.cfg.FromAddress); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	from := netmail.Address{Name: s.cfg.FromName, Address: s.cfg.FromAddress}
	headers := []string{
		"From: " + from.String(),
		"To: " + (&netmail.Address{Address: to}).String(),
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
	}
	if _, err := fmt.Fprint(w, strings.Join(headers, "\r\n")+"\r\n\r\n"+body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}
