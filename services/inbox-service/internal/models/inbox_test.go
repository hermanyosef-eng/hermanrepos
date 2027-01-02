package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatusAfterReply(t *testing.T) {
	for _, tc := range []struct {
		status  string
		byAdmin bool
		want    string
	}{
		{TicketOpen, true, TicketInProgress},
		{TicketOpen, false, TicketOpen},
		{TicketInProgress, true, TicketInProgress},
		{TicketInProgress, false, TicketInProgress},
		{TicketResolved, true, TicketResolved},
		{TicketResolved, false, TicketOpen},
	} {
		assert.Equal(t, tc.want, StatusAfterReply(tc.status, tc.byAdmin), "%s admin=%v", tc.status, tc.byAdmin)
	}
}

func TestTicketInput(t *testing.T) {
	in := TicketInput{Subject: "  Refund belum masuk ", Category: "refund", Body: " Sudah 3 hari "}
	assert.Empty(t, in.Normalize())
	assert.Equal(t, TicketInput{Subject: "Refund belum masuk", Category: "refund", Body: "Sudah 3 hari"}, in)
	for _, bad := range []TicketInput{
		{Subject: "Hai", Category: "refund", Body: "Isi"}, {Subject: "Refund belum masuk", Category: "lain", Body: "Isi"},
		{Subject: "Refund belum masuk", Category: "refund", Body: "  "},
	} {
		assert.Len(t, bad.Normalize(), 1)
	}
}

func TestCleanMessage(t *testing.T) {
	for in, ok := range map[string]bool{"": false, " \n ": false, "a": true, "a\x00b": false,
		strings.Repeat("é", MaxMessageLength): true, strings.Repeat("a", MaxMessageLength+1): false} {
		_, got := CleanMessage(in)
		assert.Equal(t, ok, got)
	}
}
