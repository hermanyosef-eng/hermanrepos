package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/repository"
)

// HandleEvent mengirim email untuk event dari service lain.
func (a *Auth) HandleEvent(ctx context.Context, e events.Event) error {
	if e.Type == events.CancellationRequiresAdmin {
		return a.notifyAdmins(ctx, e)
	}
	var n events.Notification
	if err := json.Unmarshal(e.Data, &n); err != nil {
		return err
	}
	if n.Email != "" {
		return a.mail.SendNotification(n.Email, n.Name, n.Subject, n.Body)
	}
	u, err := a.users.ByID(ctx, n.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		slog.Warn("notifikasi dilewati, akun tidak ada", "event_id", e.ID, "user_id", n.UserID)
		return nil
	}
	if err != nil {
		return err
	}
	if u.IsDeleted() {
		return nil
	}
	if f := n.Attachment; f != nil {
		return a.mail.SendAttachment(u.Email, u.FullName, n.Subject, n.Body, f.Name, f.Data)
	}
	return a.mail.SendNotification(u.Email, u.FullName, n.Subject, n.Body)
}

// notifyAdmins mengabari semua admin aktif. Dianggap gagal hanya jika tidak ada satu pun email yang terkirim,
// supaya percobaan ulang tidak mengirim email ganda.
func (a *Auth) notifyAdmins(ctx context.Context, e events.Event) error {
	var c events.Cancellation
	if err := json.Unmarshal(e.Data, &c); err != nil {
		return err
	}
	admins, err := a.users.ActiveAdmins(ctx)
	if err != nil {
		return err
	}
	body := fmt.Sprintf("Ada permintaan pembatalan yang perlu kamu putuskan karena salah satu pihak sedang nonaktif.\n\n"+
		"Space: %s\nAlasan: %s\n\nBuka %s/admin/cancellations untuk menyetujui atau menolak.", c.SpaceTitle, c.Reason, a.cfg.PublicAppURL)
	sent, failed := 0, error(nil)
	for _, u := range admins {
		if err := a.mail.SendNotification(u.Email, u.FullName, "Permintaan refund menunggu keputusan admin", body); err != nil {
			slog.Error("email admin gagal", "user_id", u.ID, "err", err)
			failed = err
			continue
		}
		sent++
	}
	if sent == 0 {
		return failed
	}
	return nil
}
