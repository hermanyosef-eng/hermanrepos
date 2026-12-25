package handlers

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
	"lockinspace/space-service/internal/services"
)

type blogHandler struct{ blog *services.Blog }

// BlogRoutes memasang endpoint baca untuk publik dan editor untuk admin.
func BlogRoutes(r *gin.Engine, blog *services.Blog, jwtSecret string) {
	h := &blogHandler{blog}
	r.GET("/api/v1/blog/posts", h.published)
	r.GET("/api/v1/blog/posts/:slug", h.publishedPost)

	admin := r.Group("/api/v1/admin/blog", middleware.Auth(jwtSecret, middleware.Admins...))
	admin.GET("/posts", h.all)
	admin.POST("/posts", h.create)
	admin.GET("/posts/:id", validID, h.one)
	admin.PUT("/posts/:id", validID, h.update)
	admin.DELETE("/posts/:id", validID, h.delete)
	admin.POST("/preview", h.preview)
}

// published menerima ?category=artikel,pemberitahuan. Kosong berarti semua kategori.
func (h *blogHandler) published(c *gin.Context) {
	categories := strings.Split(c.Query("category"), ",")
	if c.Query("category") == "" {
		categories = categories[:0]
		for k := range models.BlogCategories {
			categories = append(categories, k)
		}
	}
	if slices.ContainsFunc(categories, func(s string) bool { return models.BlogCategories[s] == "" }) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "category tidak dikenal")
		return
	}
	list, err := h.blog.Published(c, categories)
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *blogHandler) publishedPost(c *gin.Context) {
	p, err := h.blog.PublishedBySlug(c, c.Param("slug"))
	reply(c, http.StatusOK, "OK", p, err)
}

func (h *blogHandler) all(c *gin.Context) {
	list, err := h.blog.All(c)
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *blogHandler) one(c *gin.Context) {
	p, err := h.blog.Get(c, c.Param("id"))
	reply(c, http.StatusOK, "OK", p, err)
}

const notSynced = " WordPress belum diperbarui karena tidak bisa dihubungi. Simpan ulang nanti untuk mencoba lagi."

func (h *blogHandler) create(c *gin.Context) {
	var in models.BlogInput
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	p, synced, err := h.blog.Create(c, middleware.UserID(c), in)
	replySaved(c, http.StatusCreated, p, synced, err)
}

func (h *blogHandler) update(c *gin.Context) {
	var in models.BlogInput
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	p, synced, err := h.blog.Update(c, c.Param("id"), in)
	replySaved(c, http.StatusOK, p, synced, err)
}

func replySaved(c *gin.Context, status int, p models.BlogPost, synced bool, err error) {
	if errors.Is(err, repository.ErrDuplicate) {
		response.Fail(c, http.StatusConflict, "SLUG_TAKEN", "Slug ini sudah dipakai artikel lain")
		return
	}
	msg := "Draf disimpan."
	if p.Status == models.PostPublished {
		msg = "Artikel diterbitkan."
	}
	if !synced {
		msg += notSynced
	}
	// Pesannya ikut di data karena client frontend hanya meneruskan data.
	reply(c, status, msg, gin.H{"post": p, "notice": msg, "synced": synced}, err)
}

func (h *blogHandler) delete(c *gin.Context) {
	synced, err := h.blog.Delete(c, c.Param("id"))
	msg := "Artikel dihapus."
	if !synced {
		msg += " Salinannya di WordPress belum terhapus, hapus manual lewat wp-admin."
	}
	reply(c, http.StatusOK, msg, gin.H{"notice": msg, "synced": synced}, err)
}

// preview merender isi dengan cara yang sama seperti halaman publik: Markdown untuk halaman situs, HTML untuk artikel.
func (h *blogHandler) preview(c *gin.Context) {
	var in struct {
		Content string `json:"content"`
		Format  string `json:"format"`
	}
	if !bind(c, &in) {
		return
	}
	if in.Format == models.FormatHTML {
		reply(c, http.StatusOK, "OK", gin.H{"html": models.SanitizeHTML(in.Content)}, nil)
		return
	}
	html, err := services.RenderMarkdown(in.Content)
	reply(c, http.StatusOK, "OK", gin.H{"html": html}, err)
}
