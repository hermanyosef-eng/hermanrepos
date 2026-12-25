package handlers

import (
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

// oauthStart dibuka langsung oleh browser, jadi semua jawabannya redirect.
func (h *Handler) oauthStart(c *gin.Context) {
	target, err := h.auth.OAuthStart(c.Param("provider"), c.Query("challenge"))
	if err != nil {
		h.oauthFailed(c, err)
		return
	}
	c.Redirect(http.StatusSeeOther, target)
}

func (h *Handler) oauthFailed(c *gin.Context, err error) {
	reason := "failed"
	switch {
	case errors.Is(err, services.ErrOAuthUnavailable):
		reason = "unavailable"
	case errors.Is(err, services.ErrOAuthTaken):
		reason = "taken"
	case errors.Is(err, services.ErrInactive):
		reason = "inactive"
	default:
		slog.Warn("login provider gagal", "provider", c.Param("provider"), "err", err)
	}
	c.Redirect(http.StatusSeeOther, h.appURL+"/auth?oauth="+reason)
}

// Pengganti halaman Google dan Apple di development, supaya alurnya bisa dicoba tanpa client ID.
var oauthMockPage = template.Must(template.New("mock").Parse(`<!doctype html>
<html lang="id"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Simulasi login {{.Provider}}</title>
<style>body{font:16px system-ui;max-width:24rem;margin:10vh auto;padding:0 1rem;color-scheme:light dark}label{display:grid;gap:.35rem;margin:1rem 0}input,button{font:inherit;padding:.7rem 1rem;border-radius:1rem;border:1px solid #8886}button{cursor:pointer}</style>
<h1>Simulasi login {{.Provider}}</h1>
<p>Hanya ada di development. Halaman ini bukan milik {{.Provider}} dan tidak meminta password.</p>
<form method="post" action="callback">
<input type="hidden" name="state" value="{{.State}}">
<label>Email <input name="email" type="email" required autofocus></label>
<label>Nama <input name="name" required maxlength="100"></label>
<button>Lanjutkan</button>
</form></html>`))

func (h *Handler) oauthMock(c *gin.Context) {
	provider := c.Param("provider")
	if !h.auth.OAuthMock(provider) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Halaman tidak ditemukan")
		return
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	_ = oauthMockPage.Execute(c.Writer, gin.H{"Provider": map[string]string{"google": "Google", "apple": "Apple"}[provider], "State": c.Query("state")})
}

// oauthCallback menerima query (Google) dan form (Apple, simulasi). Kode sesi ditaruh setelah "#" supaya tidak tercatat di log server.
func (h *Handler) oauthCallback(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	field := func(name string) string { return strings.TrimSpace(c.Request.FormValue(name)) }
	if reason := field("error"); reason != "" { // Misalnya user menekan Batal di halaman provider.
		h.oauthFailed(c, services.ErrOAuthFailed)
		return
	}
	in := services.OAuthCallback{State: field("state"), Code: field("code")}
	var apple struct {
		Name struct{ FirstName, LastName string } `json:"name"`
	}
	if json.Unmarshal([]byte(field("user")), &apple) == nil {
		in.Name = strings.TrimSpace(apple.Name.FirstName + " " + apple.Name.LastName)
	}
	if email := models.NormalizeLogin(field("email")); email != "" {
		in.Mock = services.OAuthProfile{Subject: "mock:" + email, Email: email, Name: field("name"), EmailVerified: true}
	}
	code, err := h.auth.OAuthFinish(c, c.Param("provider"), in)
	if err != nil {
		h.oauthFailed(c, err)
		return
	}
	c.Redirect(http.StatusSeeOther, h.appURL+"/auth/callback#code="+url.QueryEscape(code))
}

func (h *Handler) oauthExchange(c *gin.Context) {
	var in struct {
		Code     string `json:"code" binding:"required,max=2048"`
		Verifier string `json:"verifier" binding:"required,max=512"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "code dan verifier wajib diisi")
		return
	}
	s, err := h.auth.OAuthExchange(c, in.Code, in.Verifier)
	if errors.Is(err, services.ErrInvalidToken) {
		response.Fail(c, http.StatusUnauthorized, "OAUTH_CODE_INVALID", "Login tidak bisa diselesaikan. Coba lagi dari halaman masuk.")
		return
	}
	if err != nil {
		response.Internal(c, err)
		return
	}
	h.session(c, http.StatusOK, "Login berhasil", s)
}

func (h *Handler) completeProfile(c *gin.Context) {
	var in models.ProfileCompletion
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	s, err := h.auth.CompleteProfile(c, middleware.UserID(c), in)
	var invalid services.InvalidError
	switch {
	case err == nil:
		h.session(c, http.StatusOK, "Profil lengkap", s)
	case errors.As(err, &invalid):
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Profil belum bisa disimpan", invalid...)
	case errors.Is(err, services.ErrProfileCompleted):
		response.Fail(c, http.StatusConflict, "PROFILE_COMPLETED", "Profil ini sudah lengkap")
	default:
		failTarget(c, err)
	}
}
