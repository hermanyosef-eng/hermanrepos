package services

import (
	"context"
	"time"

	"lockinspace/auth-service/internal/models"
)

// Store adalah penyimpanan akun dan undangan. Implementasinya repository.Users; unit test memakai mock.
type Store interface {
	Create(ctx context.Context, in models.RegisterInput, hash string) (models.User, error)
	SeedAccount(ctx context.Context, a models.SeedAccount, hash string) (created bool, err error)
	RenameSeed(ctx context.Context, a models.SeedAccount) error
	ByLogin(ctx context.Context, login string) (models.User, error)
	ByID(ctx context.Context, id string) (models.User, error)
	List(ctx context.Context, search, role string) ([]models.User, error)
	Lookup(ctx context.Context, ids []string) ([]models.UserSummary, error)
	Accounts(ctx context.Context, ids []string) ([]models.User, error)
	IDsByEmail(ctx context.Context, emails []string) (map[string]string, error)
	ActiveAdmins(ctx context.Context) ([]models.User, error)
	Update(ctx context.Context, id string, in models.AdminUserInput) (models.User, error)
	UpdateBrand(ctx context.Context, id string, in models.BrandInput) (models.User, error)
	MarkVerified(ctx context.Context, id, email string) error
	AddCapabilities(ctx context.Context, id string, caps []string, in models.SpaceownerInput) (models.User, error)
	SetAvatar(ctx context.Context, id string, url *string) (old *string, err error)
	SetPassword(ctx context.Context, id, hash string) error
	SetActive(ctx context.Context, id string, active bool, sync func() error) (models.User, error)

	PublicFiles(ctx context.Context, id string) ([]string, error)
	DeleteAccount(ctx context.Context, id, hash string, sync func() error) (avatar *string, err error)

	CompleteProfile(ctx context.Context, id string, in models.ProfileCompletion) (models.User, error)
	ByOAuth(ctx context.Context, provider, subject string) (models.User, error)
	CreateOAuth(ctx context.Context, name, email, provider, subject string) (models.User, error)
	LinkOAuth(ctx context.Context, id, provider, subject string) error
	ConsumeToken(ctx context.Context, hash string, expires time.Time) (fresh bool, err error)

	PINHash(ctx context.Context, userID string) (string, error)
	SetPIN(ctx context.Context, userID, hash string) error
	TouchSession(ctx context.Context, userID, sessionID string) error
	HasSuperadmin(ctx context.Context) (bool, error)
	RecoverSuperadmin(ctx context.Context, email, hash string) (models.User, error)
	SetActiveSession(ctx context.Context, userID, sessionID string) error
	RevokeToken(ctx context.Context, hash string, expires time.Time) error
	TokenRevoked(ctx context.Context, hash string) (bool, error)

	Balance(ctx context.Context, userID string) (models.Balance, error)
	CreditRefund(ctx context.Context, in models.RefundInput) (credited bool, err error)

	CreateCode(ctx context.Context, c models.AuthCode) (id string, err error)
	LatestCode(ctx context.Context, userID, purpose string) (models.AuthCode, error)
	AttemptCode(ctx context.Context, id string) (models.AuthCode, error)
	ConsumeCode(ctx context.Context, id string) (fresh bool, err error)

	CreateInvitation(ctx context.Context, email, invitedBy, tokenHash string, expires time.Time) (models.Invitation, error)
	AcceptInvitation(ctx context.Context, tokenHash, name, username, hash string) (models.User, error)
}

// Mailer mengirim email. Implementasinya mail.Sender.
type Mailer interface {
	SendVerification(to, name, link string) error
	SendInvitation(to, inviter, link string) error
	SendNotification(to, name, subject, body string) error
	SendAttachment(to, name, subject, body, filename string, data []byte) error
	SendText(to, subject, body string) error
}
