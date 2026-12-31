package mail

import (
	"mime"
	"mime/multipart"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMimeBodyLampiran(t *testing.T) {
	kind, body, err := mimeBody("Halo", nil)
	require.NoError(t, err)
	assert.Equal(t, "text/plain; charset=utf-8", kind)
	assert.Equal(t, "Halo", body)

	kind, body, err = mimeBody("Halo", []attachment{{"INV-1.pdf", []byte(strings.Repeat("x", 200))}})
	require.NoError(t, err)
	_, params, err := mime.ParseMediaType(kind)
	require.NoError(t, err)
	r := multipart.NewReader(strings.NewReader(body), params["boundary"])
	_, err = r.NextPart()
	require.NoError(t, err)
	file, err := r.NextPart()
	require.NoError(t, err)
	assert.Equal(t, "INV-1.pdf", file.FileName())
	for _, line := range strings.Split(body, "\r\n") {
		assert.LessOrEqual(t, len(line), 100)
	}
}
