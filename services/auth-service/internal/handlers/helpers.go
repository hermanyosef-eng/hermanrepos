package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/response"
)

// pathID menolak :id yang bukan UUID sebelum sampai ke database.
func pathID(c *gin.Context) {
	if !uuidRe.MatchString(c.Param("id")) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	}
}

func bindInbox(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return false
	}
	return true
}
