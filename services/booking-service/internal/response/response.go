// Package response menyeragamkan format JSON API LockinSpace.
package response

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"

	"lockinspace/booking-service/internal/logger"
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
	logger.Note(c.Writer, code+": "+strings.Join(append([]string{msg}, details...), "; "))
	c.AbortWithStatusJSON(status, envelope{Message: msg, Error: &Error{Code: code, Details: details}})
}

// Internal mencatat error asli di log dan hanya mengirim pesan umum ke client.
func Internal(c *gin.Context, err error) {
	// Teks dengan byte nol atau UTF-8 rusak ditolak PostgreSQL. Itu kesalahan input, bukan kerusakan server.
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "22021" {
		Fail(c, http.StatusBadRequest, "INVALID_JSON", "Teks memuat karakter yang tidak didukung")
		return
	}
	logger.Note(c.Writer, err.Error())
	Fail(c, http.StatusInternalServerError, "INTERNAL", "Terjadi kesalahan di server, coba lagi")
}
