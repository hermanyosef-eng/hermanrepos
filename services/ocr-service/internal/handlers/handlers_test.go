package handlers

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lockinspace/ocr-service/internal/models"
)

type fixed struct{}

func (fixed) ReadKTP(context.Context, []byte) (models.KTPData, error) {
	return models.KTPData{Name: "Dina Kusuma"}, nil
}

func TestBacaKTP(t *testing.T) {
	h := New(fixed{}, "token-uji", 1)
	send := func(token, field string) *httptest.ResponseRecorder {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, _ := form.CreateFormFile(field, "ktp")
		_, _ = part.Write([]byte("foto"))
		_ = form.Close()
		req := httptest.NewRequest(http.MethodPost, "/v1/ktp", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	if got := send("salah", "image").Code; got != http.StatusUnauthorized {
		t.Errorf("token salah membalas %d", got)
	}
	if got := send("token-uji", "lain").Code; got != http.StatusBadRequest {
		t.Errorf("tanpa foto membalas %d", got)
	}
	if w := send("token-uji", "image"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"name":"Dina Kusuma"`) {
		t.Errorf("hasil %d %s", w.Code, w.Body)
	}
}
