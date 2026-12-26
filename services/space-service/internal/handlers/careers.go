package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/response"
)

// CareerStore menyimpan lowongan kerja. Implementasinya repository.Repo.
type CareerStore interface {
	OpenCareers(ctx context.Context, f models.CareerFilter) ([]models.Career, error)
	Careers(ctx context.Context) ([]models.Career, error)
	CreateCareer(ctx context.Context, userID string, in models.CareerInput) (models.Career, error)
	UpdateCareer(ctx context.Context, id string, change func(models.Career) (models.CareerInput, error)) (models.Career, error)
	DeleteCareer(ctx context.Context, id string) error
}

type careerHandler struct{ store CareerStore }

const maxCareerSearch = 100

// CareerRoutes memasang lowongan kerja: baca untuk publik, kelola hanya untuk superadmin dan co_admin.
func CareerRoutes(r *gin.Engine, store CareerStore, jwtSecret string) {
	h := &careerHandler{store}
	r.GET("/api/v1/careers", h.public)

	admin := r.Group("/api/v1/admin/careers", middleware.HiddenAdmin(jwtSecret))
	admin.GET("", h.all)
	admin.POST("", h.create)
	admin.PATCH("/:id", validID, h.update)
	admin.DELETE("/:id", validID, h.remove)
}

func (h *careerHandler) public(c *gin.Context) {
	q := c.Query("q")
	if utf8.RuneCountInString(q) > maxCareerSearch {
		invalid(c, []string{"Kata kunci maksimal 100 karakter"})
		return
	}
	list, err := h.store.OpenCareers(c, models.CareerFilter{Department: strings.TrimSpace(c.Query("department")), Words: strings.Fields(q)})
	out := make([]models.PublicCareer, len(list))
	for i, j := range list {
		out[i] = j.PublicCareer
	}
	reply(c, http.StatusOK, "OK", out, err)
}

func (h *careerHandler) all(c *gin.Context) {
	status := c.DefaultQuery("status", "all")
	if !slices.Contains([]string{"all", models.CareerActive, models.CareerExpired, models.CareerInactive}, status) {
		invalid(c, []string{"Status harus all, active, expired, atau inactive"})
		return
	}
	list, err := h.store.Careers(c)
	out, now := []models.Career{}, time.Now()
	for _, j := range list {
		if j.SetStatus(now); status == "all" || j.Status == status {
			out = append(out, j)
		}
	}
	reply(c, http.StatusOK, "OK", out, err)
}

func (h *careerHandler) create(c *gin.Context) {
	in := models.CareerInput{EmploymentType: models.EmploymentTypes[0], IsActive: true}
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	j, err := h.store.CreateCareer(c, middleware.UserID(c), in)
	careerReply(c, http.StatusCreated, "Lowongan ditambahkan", j, err)
}

var errCareerJSON = errors.New("JSON lowongan tidak valid")

func (h *careerHandler) update(c *gin.Context) {
	// Dibaca sebelum transaksi, supaya koneksi yang lambat tidak menahan admin lain.
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		careerReply(c, 0, "", models.Career{}, errCareerJSON)
		return
	}
	j, err := h.store.UpdateCareer(c, c.Param("id"), func(j models.Career) (models.CareerInput, error) {
		in := j.Input()
		if err := json.Unmarshal(body, &in); err != nil {
			return in, errCareerJSON
		}
		if errs := in.Validate(); len(errs) > 0 {
			return in, invalidInput(errs)
		}
		return in, nil
	})
	careerReply(c, http.StatusOK, "Lowongan disimpan", j, err)
}

func (h *careerHandler) remove(c *gin.Context) {
	reply(c, http.StatusOK, "Lowongan dihapus", nil, h.store.DeleteCareer(c, c.Param("id")))
}

func careerReply(c *gin.Context, status int, msg string, j models.Career, err error) {
	var errs invalidInput
	switch {
	case errors.As(err, &errs):
		invalid(c, errs)
	case errors.Is(err, errCareerJSON):
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
	default:
		j.SetStatus(time.Now())
		reply(c, status, msg, j, err)
	}
}
