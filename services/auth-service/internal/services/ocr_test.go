package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBacaKTPHanyaFileSendiri(t *testing.T) {
	s, _, _ := newIdentity(t)
	in := kycPhotos(t, s, ownerID)
	_, err := s.ReadKTP(t.Context(), otherID, in.IDDocument)
	assert.ErrorIs(t, err, ErrKYCFile)
	got, err := s.ReadKTP(t.Context(), ownerID, in.IDDocument)
	assert.NoError(t, err)
	assert.Empty(t, got, "tanpa penyedia OCR formulir diisi sendiri")
}
