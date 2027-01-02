package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"lockinspace/inbox-service/internal/events"
	"lockinspace/inbox-service/internal/models"
	"lockinspace/inbox-service/internal/repository"
)

var (
	ErrReadOnlyThread = errors.New("thread ini tidak bisa ditulisi")
	ErrGroupMessage   = errors.New("pesan kosong atau terlalu panjang")
)

type CommunityStore interface {
	CommunityThreads(ctx context.Context, communityID, name string) ([]models.Thread, error)
	Thread(ctx context.Context, id string) (models.Thread, error)
	ThreadMessages(ctx context.Context, threadID string) ([]models.ThreadMessage, error)
	AddThreadMessage(ctx context.Context, threadID, senderID, body string) (models.ThreadMessage, error)
	AddJoinRequest(ctx context.Context, eventID, communityID, name, userID, body string) (bool, error)
}

// CommunityDirectory menanyakan keanggotaan dan alamat webhook ke auth-service.
type CommunityDirectory interface {
	Community(ctx context.Context, id, userID string) (models.CommunityRef, error)
	Webhook(ctx context.Context, communityID string) (models.Webhook, error)
	Lookup(ctx context.Context, ids []string) (map[string]models.User, error)
}

type Communities struct {
	store CommunityStore
	auth  CommunityDirectory
	hooks WebhookSender
	// appURL dipakai untuk link di pesan Discord atau Slack.
	appURL string
}

func NewCommunities(store CommunityStore, auth CommunityDirectory, hooks WebhookSender, appURL string) *Communities {
	return &Communities{store, auth, hooks, strings.TrimRight(appURL, "/")}
}

// membership menjawab ErrNotFound untuk bukan anggota, supaya isi grup tidak bisa ditebak.
func (s *Communities) membership(ctx context.Context, communityID, userID string) (models.CommunityRef, error) {
	ref, err := s.auth.Community(ctx, communityID, userID)
	if err == nil && !ref.Member {
		err = repository.ErrNotFound
	}
	return ref, err
}

func (s *Communities) Threads(ctx context.Context, userID, communityID string) ([]models.Thread, error) {
	ref, err := s.membership(ctx, communityID, userID)
	if err != nil {
		return nil, err
	}
	all, err := s.store.CommunityThreads(ctx, communityID, ref.Name)
	out := []models.Thread{}
	for _, t := range all {
		if ref.Sees(t.Type) {
			t.CanPost = ref.Posts(t.Type)
			out = append(out, t)
		}
	}
	return out, err
}

// thread memeriksa keanggotaan penanya di komunitas pemilik thread.
func (s *Communities) thread(ctx context.Context, userID, threadID string) (models.Thread, models.CommunityRef, error) {
	t, err := s.store.Thread(ctx, threadID)
	if err != nil {
		return t, models.CommunityRef{}, err
	}
	ref, err := s.membership(ctx, t.CommunityID, userID)
	if err == nil && !ref.Sees(t.Type) {
		err = repository.ErrNotFound
	}
	return t, ref, err
}

func (s *Communities) Messages(ctx context.Context, userID, threadID string) ([]models.ThreadMessage, error) {
	if _, _, err := s.thread(ctx, userID, threadID); err != nil {
		return nil, err
	}
	list, err := s.store.ThreadMessages(ctx, threadID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, m := range list {
		ids = append(ids, m.SenderID)
	}
	people, err := s.auth.Lookup(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range list {
		u := people[list[i].SenderID]
		list[i].SenderName, list[i].AvatarURL = u.PublicName(), u.PublicAvatar()
	}
	return list, nil
}

func (s *Communities) Post(ctx context.Context, userID, threadID, body string) (models.ThreadMessage, error) {
	var none models.ThreadMessage
	t, ref, err := s.thread(ctx, userID, threadID)
	if err != nil {
		return none, err
	}
	if !ref.Posts(t.Type) {
		return none, ErrReadOnlyThread
	}
	body = strings.TrimSpace(body)
	if body == "" || utf8.RuneCountInString(body) > models.MaxGroupMessage {
		return none, ErrGroupMessage
	}
	return s.store.AddThreadMessage(ctx, threadID, userID, body)
}

// HandleJoinRequest mencatat permintaan bergabung, memberi tahu leader, dan meneruskannya ke Discord atau Slack.
func (s *Communities) HandleJoinRequest(ctx context.Context, e events.Event, notify func(context.Context, string, []models.Notification) error) error {
	var in events.CommunityJoin
	if err := json.Unmarshal(e.Data, &in); err != nil {
		return err
	}
	body := in.Message
	if body == "" {
		body = "-"
	}
	added, err := s.store.AddJoinRequest(ctx, e.ID, in.CommunityID, in.CommunityName, in.UserID, body)
	if err != nil {
		return err
	}
	var list []models.Notification
	for _, leader := range in.Leaders {
		list = append(list, models.Notification{UserID: leader, Type: "community", Title: "Permintaan bergabung: " + in.CommunityName, Body: in.UserName, LinkURL: in.LinkURL})
	}
	if err := notify(ctx, e.ID, list); err != nil {
		return err
	}
	if !added { // event terkirim ulang; webhook-nya sudah pernah dikirim
		return nil
	}
	hook, err := s.auth.Webhook(ctx, in.CommunityID)
	if err != nil {
		return err
	}
	// Dikirim di belakang supaya webhook yang lambat tidak menahan antrean.
	go s.hooks.Send(hook, JoinAlert(in.CommunityName, in.UserName, in.Message, s.appURL+in.LinkURL))
	return nil
}
