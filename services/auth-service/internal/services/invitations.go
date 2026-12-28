package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

const invitationTTL = 72 * time.Hour

var ErrMail = errors.New("email gagal dikirim")

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// InviteAdmin mengirim link undangan co_admin. Hanya superadmin yang boleh menambah admin. Email yang sudah punya akun ditolak.
func (a *Auth) InviteAdmin(ctx context.Context, adminID, email string) (models.Invitation, error) {
	admin, err := a.users.ByID(ctx, adminID)
	if err != nil {
		return models.Invitation{}, err
	}
	if !admin.IsActive || admin.Role != models.RoleSuperadmin {
		return models.Invitation{}, ErrNotAllowed
	}
	if _, err := a.users.ByLogin(ctx, email); err == nil {
		return models.Invitation{}, repository.ErrEmailTaken
	} else if !errors.Is(err, repository.ErrNotFound) {
		return models.Invitation{}, err
	}
	token := rand.Text()
	inv, err := a.users.CreateInvitation(ctx, email, adminID, hashToken(token), time.Now().Add(invitationTTL))
	if err != nil {
		return inv, err
	}
	// Token ditaruh setelah "#", jadi tidak ikut terkirim ke server atau tercatat di log saat link dibuka.
	if err := a.mail.SendInvitation(email, admin.FullName, a.cfg.PublicAppURL+"/admin/invite#"+token); err != nil {
		return inv, fmt.Errorf("%w: %w", ErrMail, err)
	}
	return inv, nil
}

func (a *Auth) AcceptInvitation(ctx context.Context, in models.AcceptInvitationInput) (Session, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return Session{}, err
	}
	u, err := a.users.AcceptInvitation(ctx, hashToken(in.Token), in.FullName, in.Username, string(hash))
	if errors.Is(err, repository.ErrNotFound) {
		return Session{}, ErrInvalidToken
	}
	if err != nil {
		return Session{}, err
	}
	return a.session(ctx, u)
}
