package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPeringatanErrorBerulang(t *testing.T) {
	var got []string
	hook := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, string(body))
	}))
	defer hook.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "booking-service.log")
	add := func(line string, n int) {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		require.NoError(t, err)
		defer f.Close()
		for range n {
			_, err = f.WriteString(line + "\n")
			require.NoError(t, err)
		}
	}
	const boom = `{"level":"ERROR","service":"booking-service","msg":"database mati","error":"rahasia"}`
	add(boom, 10) // sudah ada sebelum menyala

	a := &alerter{dir: dir, threshold: 3, send: alertSender(hook.URL, "", ""), offsets: map[string]int64{}}
	now := time.Now()
	a.check(context.Background(), now)
	add(`{"level":"WARN","service":"booking-service","msg":"biasa"}`, 5)
	add(boom, 2)
	a.check(context.Background(), now)
	assert.Empty(t, got)

	add(boom, 1)
	a.check(context.Background(), now)
	require.Len(t, got, 1)
	assert.Contains(t, got[0], "3x booking-service: database mati")
	assert.NotContains(t, got[0], "rahasia")

	add(boom, 5)
	a.check(context.Background(), now.Add(time.Minute))
	assert.Len(t, got, 1, "tidak dikirim lagi selama masa tenang")
}
