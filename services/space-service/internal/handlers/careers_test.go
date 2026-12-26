package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
)

// memCareers meniru aturan SQL-nya. SQL yang sebenarnya diuji di tests/integration/careers_test.go.
type memCareers struct{ list []models.Career }

func (m *memCareers) OpenCareers(_ context.Context, f models.CareerFilter) (out []models.Career, _ error) {
	for _, j := range m.list {
		text := strings.ToLower(j.Title + "\n" + j.Requirements)
		if j.Location != nil {
			text += "\n" + strings.ToLower(*j.Location)
		}
		miss := slices.ContainsFunc(f.Words, func(w string) bool { return !strings.Contains(text, strings.ToLower(w)) })
		inDepartment := f.Department == "" || j.Department != nil && strings.EqualFold(*j.Department, f.Department)
		if j.IsActive && (j.ExpiresAt == nil || j.ExpiresAt.After(time.Now())) && inDepartment && !miss {
			out = append(out, j)
		}
	}
	return out, nil
}

func (m *memCareers) Careers(context.Context) ([]models.Career, error) { return m.list, nil }

func apply(j *models.Career, in models.CareerInput) {
	j.Title, j.Department, j.Location, j.EmploymentType, j.Description = in.Title, in.Department, in.Location, in.EmploymentType, in.Description
	j.Requirements, j.ApplyURL, j.ExpiresAt, j.IsActive = in.Requirements, in.ApplyURL, in.ExpiresAt, in.IsActive
}

func (m *memCareers) CreateCareer(_ context.Context, userID string, in models.CareerInput) (j models.Career, _ error) {
	j.ID, j.CreatedBy = fmt.Sprintf("11111111-1111-4111-8111-%012d", len(m.list)+1), &userID
	apply(&j, in)
	m.list = append(m.list, j)
	return j, nil
}

func (m *memCareers) UpdateCareer(_ context.Context, id string, change func(models.Career) (models.CareerInput, error)) (models.Career, error) {
	for i := range m.list {
		if m.list[i].ID == id {
			in, err := change(m.list[i])
			if err == nil {
				apply(&m.list[i], in)
			}
			return m.list[i], err
		}
	}
	return models.Career{}, repository.ErrNotFound
}

func (m *memCareers) DeleteCareer(_ context.Context, id string) error {
	n := len(m.list)
	if m.list = slices.DeleteFunc(m.list, func(j models.Career) bool { return j.ID == id }); len(m.list) == n {
		return repository.ErrNotFound
	}
	return nil
}

type careerApp struct {
	*faqApp
	store *memCareers
}

func newCareerApp(t *testing.T) *careerApp {
	gin.SetMode(gin.TestMode)
	a := &careerApp{&faqApp{t: t, r: gin.New()}, &memCareers{}}
	CareerRoutes(a.r, a.store, pageSecret)
	return a
}

func (a *careerApp) add(fields map[string]any) models.Career {
	a.t.Helper()
	raw, err := json.Marshal(fields)
	require.NoError(a.t, err)
	w := a.call(http.MethodPost, "/admin/careers", "superadmin", string(raw))
	require.Equal(a.t, http.StatusCreated, w.Code, w.Body.String())
	return decodeData[models.Career](a.t, w)
}

func (a *careerApp) titles(path, role string) []string {
	a.t.Helper()
	w := a.call(http.MethodGet, path, role, "")
	require.Equal(a.t, http.StatusOK, w.Code, w.Body.String())
	out := []string{}
	for _, j := range decodeData[[]models.PublicCareer](a.t, w) {
		out = append(out, j.Title)
	}
	return out
}

func TestLowonganKedaluwarsaBisaTayangUlang(t *testing.T) {
	a := newCareerApp(t)
	past, future := time.Now().Add(-time.Hour).Format(time.RFC3339), time.Now().Add(24*time.Hour).Format(time.RFC3339)
	a.add(map[string]any{"title": "Tanpa batas", "requirements": "SQL"})
	old := a.add(map[string]any{"title": "Lama", "requirements": "Go", "expires_at": past})
	a.add(map[string]any{"title": "Dimatikan", "requirements": "Go", "expires_at": past, "is_active": false})
	assert.Equal(t, models.CareerExpired, old.Status)
	assert.Equal(t, "u-superadmin", *old.CreatedBy, "created_by berasal dari JWT")

	assert.Equal(t, []string{"Tanpa batas"}, a.titles("/careers", ""))
	for status, want := range map[string][]string{
		"": {"Tanpa batas", "Lama", "Dimatikan"}, "all": {"Tanpa batas", "Lama", "Dimatikan"}, "active": {"Tanpa batas"}, "expired": {"Lama"}, "inactive": {"Dimatikan"},
	} {
		path := "/admin/careers"
		if status != "" {
			path += "?status=" + status
		}
		assert.Equal(t, want, a.titles(path, "co_admin"), status)
	}
	assert.Equal(t, 422, a.call(http.MethodGet, "/admin/careers?status=lain", "co_admin", "").Code)

	path := "/admin/careers/" + old.ID
	w := a.call(http.MethodPatch, path, "co_admin", `{"expires_at":"`+future+`"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	got := decodeData[models.Career](t, w)
	assert.Equal(t, []string{models.CareerActive, "Lama", "Go"}, []string{got.Status, got.Title, got.Requirements}, "kolom lain tidak berubah")
	assert.Equal(t, []string{"Tanpa batas", "Lama"}, a.titles("/careers", ""))

	require.Equal(t, 200, a.call(http.MethodPatch, path, "co_admin", `{"expires_at":null}`).Code)
	assert.Nil(t, a.store.list[1].ExpiresAt, "null menghapus batas waktunya")
	require.Equal(t, 200, a.call(http.MethodPatch, path, "co_admin", `{"is_active":false}`).Code)
	assert.Equal(t, []string{"Tanpa batas"}, a.titles("/careers", ""))
	require.Equal(t, 200, a.call(http.MethodDelete, path, "co_admin", "").Code)
	assert.Equal(t, 404, a.call(http.MethodDelete, path, "co_admin", "").Code)
	assert.Equal(t, 404, a.call(http.MethodPatch, path, "co_admin", `{}`).Code)
}

func TestCariLowongan(t *testing.T) {
	a := newCareerApp(t)
	a.add(map[string]any{"title": "Backend Engineer", "requirements": "Golang\nPostgreSQL", "department": "Engineering", "location": "Jakarta"})
	a.add(map[string]any{"title": "Community Manager", "requirements": "Suka event musik", "department": "Marketing"})
	for query, want := range map[string][]string{
		"":                               {"Backend Engineer", "Community Manager"},
		"?q=ENGINEER":                    {"Backend Engineer"},
		"?q=musik":                       {"Community Manager"},
		"?q=jakarta":                     {"Backend Engineer"},
		"?q=postgresql+backend":          {"Backend Engineer"},
		"?q=tidak+ada":                   {},
		"?department=marketing":          {"Community Manager"},
		"?department=Marketing&q=golang": {},
	} {
		assert.Equal(t, want, a.titles("/careers"+query, ""), query)
	}
	assert.NotContains(t, a.call(http.MethodGet, "/careers", "", "").Body.String(), "created_by", "identitas admin tidak bocor ke publik")
	assert.Equal(t, 422, a.call(http.MethodGet, "/careers?q="+strings.Repeat("a", 101), "", "").Code)
}

func TestAdminLowonganTersembunyi(t *testing.T) {
	a := newCareerApp(t)
	id := a.add(map[string]any{"title": "Backend", "requirements": "Go"}).ID
	for _, role := range []string{"", "customer", "spaceowner"} {
		for _, r := range [][2]string{{"GET", ""}, {"POST", ""}, {"PATCH", "/" + id}, {"DELETE", "/" + id}} {
			assert.Equal(t, http.StatusNotFound, a.call(r[0], "/admin/careers"+r[1], role, `{"title":"Diganti"}`).Code, "%s %v", role, r)
		}
	}
	assert.Equal(t, "Backend", a.store.list[0].Title)
}

func TestIsianLowonganDibersihkan(t *testing.T) {
	a := newCareerApp(t)
	j := a.add(map[string]any{
		"title":        "Backend <script>alert(1)</script>&lt;img src=x onerror=alert(1)&gt; Engineer",
		"description":  "Tim R&D <b onclick=alert(1)>kecil</b>",
		"requirements": " Go < 3 tahun\r\n<iframe src=\"javascript:alert(1)\"></iframe>\nC++ & SQL ",
		"department":   "  ", "apply_url": "karier@lockinspace.test",
	})
	assert.Equal(t, "Backend Engineer", j.Title)
	assert.Equal(t, "Tim R&D kecil", *j.Description)
	assert.Equal(t, "Go < 3 tahun\n\nC++ & SQL", j.Requirements)
	assert.Nil(t, j.Department)
	assert.Equal(t, "mailto:karier@lockinspace.test", *j.ApplyURL)

	for link, ok := range map[string]bool{
		"https://forms.test/a?b=1": true, "http://forms.test": true, "mailto:a@b.test?subject=Lamaran": true, "": true,
		"javascript:alert(1)": false, "data:text/html,x": false, "//evil.test": false, "/help": false, "mailto:": false, "mailto:a": false, "ftp://a.test": false,
	} {
		body, _ := json.Marshal(map[string]string{"apply_url": link})
		w := a.call(http.MethodPatch, "/admin/careers/"+j.ID, "superadmin", string(body))
		assert.Equal(t, ok, w.Code == http.StatusOK, "%s: %s", link, w.Body)
	}
	long := strings.Repeat("a", 10_001)
	for _, body := range []string{`{"title":"<b></b>"}`, `{"title":"` + long[:151] + `"}`, `{"requirements":" "}`, `{"requirements":"` + long + `"}`, `{"description":"` + long + `"}`,
		`{"department":"` + long[:81] + `"}`, `{"location":"` + long[:101] + `"}`, `{"employment_type":"FREELANCE"}`} {
		assert.Equal(t, 422, a.call(http.MethodPatch, "/admin/careers/"+j.ID, "superadmin", body).Code, body[:min(len(body), 60)])
	}
	assert.Equal(t, 400, a.call(http.MethodPatch, "/admin/careers/"+j.ID, "superadmin", `{"expires_at":"besok"}`).Code)
	assert.Equal(t, 422, a.call(http.MethodPost, "/admin/careers", "superadmin", `{"title":"Tanpa requirements"}`).Code)
}
