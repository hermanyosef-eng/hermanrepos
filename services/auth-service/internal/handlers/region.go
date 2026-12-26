package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/response"
)

// PublicConfig adalah aturan wilayah deployment ini. Tidak memuat nama penyedia, kunci, atau alamat service.
type PublicConfig struct {
	config.Region
	// PhoneOTP adalah jalur kode verifikasi nomor telepon: whatsapp, sms, atau kosong kalau belum tersedia.
	PhoneOTP string `json:"phone_otp_channel"`
	// Countries dimulai dari negara deployment ini. Mode regional hanya berisi satu negara.
	Countries []config.Country `json:"countries"`
}

// ConfigRoutes memasang GET /config/public, sumber format alamat, dokumen KYC, telepon, dan mata uang untuk frontend.
func ConfigRoutes(r *gin.Engine, region config.Region, phoneOTP string) {
	out := PublicConfig{region, phoneOTP, region.Enabled()}
	r.GET("/api/v1/config/public", func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=60")
		response.OK(c, http.StatusOK, "OK", out)
	})
}
