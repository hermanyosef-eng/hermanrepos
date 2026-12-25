// Package response menyeragamkan format JSON API LockinSpace.
package response

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Error struct {
	Code    string   `json:"code"`
	Details []string `json:"details,omitempty"`
}

type envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Error   *Error `json:"error"`
}

func OK(c *gin.Context, status int, msg string, data any) {
	c.JSON(status, envelope{Success: true, Message: msg, Data: data})
}

func Fail(c *gin.Context, status int, code, msg string, details ...string) {
	c.AbortWithStatusJSON(status, envelope{Message: msg, Error: &Error{Code: code, Details: details}})
}

// Internal mencatat error asli di log dan hanya mengirim pesan umum ke client.
func Internal(c *gin.Context, err error) {
	slog.Error("internal error", "path", c.FullPath(), "err", err)
	Fail(c, http.StatusInternalServerError, "INTERNAL", "Terjadi kesalahan di server, coba lagi")
}
