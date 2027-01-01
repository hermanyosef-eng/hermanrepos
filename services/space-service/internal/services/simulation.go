package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
)

// SimulationFile dibaca juga oleh auth-service dan booking-service, masing-masing bagiannya sendiri.
const SimulationFile = "simulation.json"

// Ukuran semua gambar banner simulasi di frontend/public/seed.
const simBannerWidth, simBannerHeight = 1800, 600

type simulation struct {
	Categories []models.Category `json:"categories"`
	OpenTime   string            `json:"open_time"`
	CloseTime  string            `json:"close_time"`
	Spaces     []struct {
		Owner        string `json:"owner"`
		Slug         string `json:"slug"`
		CategorySlug string `json:"category_slug"`
		models.SpaceInput
	} `json:"spaces"`
	Reviews []struct {
		ID       string `json:"id"`
		Space    string `json:"space"` // slug, dari file ini atau seed_data.json
		Customer string `json:"customer"`
		Rating   int    `json:"rating"`
		Comment  string `json:"comment"`
		DaysAgo  int    `json:"days_ago"`
	} `json:"reviews"`
	Addons []struct {
		ID     string   `json:"id"`
		Owner  string   `json:"owner"`
		Spaces []string `json:"spaces"` // slug space milik Owner
		models.AddonInput
	} `json:"addons"`
	Author  string `json:"content_author"`
	Banners []struct {
		ID         string `json:"id"`
		StartsDays *int   `json:"starts_in_days"`
		EndsDays   *int   `json:"ends_in_days"`
		models.BannerInput
	} `json:"banners"`
	Posts []models.BlogInput `json:"posts"`
	FAQs  []struct {
		ID string `json:"id"`
		models.FAQInput
	} `json:"faqs"`
	Careers []struct {
		ID         string `json:"id"`
		ExpireDays *int   `json:"expires_in_days"`
		models.CareerInput
	} `json:"careers"`
}

func inDays(now time.Time, days *int) *time.Time {
	if days == nil {
		return nil
	}
	t := now.AddDate(0, 0, *days)
	return &t
}

// readSimulation memeriksa semua isi dengan aturan yang sama seperti formulirnya. Tanggalnya dihitung dari now.
func readSimulation(path string, now time.Time) (f simulation, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return f, fmt.Errorf("%s: %w", path, err)
	}
	var problems []string
	check := func(name string, errs []string) {
		if len(errs) > 0 {
			problems = append(problems, name+": "+strings.Join(errs, "; "))
		}
	}
	for i := range f.Spaces {
		s := &f.Spaces[i]
		s.CategoryID = "00000000-0000-4000-8000-000000000000" // Diganti ID dari database sebelum disimpan.
		for day := range 7 {
			s.OperatingHours = append(s.OperatingHours, models.OperatingHours{DayOfWeek: day, OpenTime: f.OpenTime, CloseTime: f.CloseTime})
		}
		check(s.Slug, s.Validate())
	}
	for i := range f.Addons {
		check("add-on "+f.Addons[i].Name, f.Addons[i].Validate())
	}
	for i := range f.Reviews {
		v := &f.Reviews[i]
		in := models.ReviewInput{BookingID: v.ID, Rating: v.Rating, Comment: v.Comment}
		check("ulasan "+v.ID, in.Validate())
		v.Comment = in.Comment
	}
	for i := range f.Banners {
		b := &f.Banners[i]
		b.StartsAt, b.EndsAt = inDays(now, b.StartsDays), inDays(now, b.EndsDays)
		check(b.Title, b.Validate())
		if !b.ValidSchedule() {
			check(b.Title, []string{"jadwal terbalik"})
		}
	}
	for i := range f.Posts {
		check(f.Posts[i].Slug, f.Posts[i].Validate())
	}
	for i := range f.FAQs {
		check(f.FAQs[i].Question, f.FAQs[i].Validate())
	}
	for i := range f.Careers {
		f.Careers[i].ExpiresAt = inDays(now, f.Careers[i].ExpireDays)
		check(f.Careers[i].Title, f.Careers[i].Validate())
	}
	if len(problems) > 0 {
		return f, errors.New("simulasi tidak valid: " + strings.Join(problems, " | "))
	}
	return f, nil
}

// SeedSimulation memuat space, room, dan konten simulasi. Hanya dijalankan lewat "server seed", setelah auth-service.
func SeedSimulation(ctx context.Context, repo *repository.Repo, path, authURL, token string) error {
	f, err := readSimulation(path, time.Now())
	if err != nil {
		return err
	}
	emails := []string{f.Author}
	for _, s := range f.Spaces {
		emails = append(emails, s.Owner)
	}
	for _, v := range f.Reviews {
		emails = append(emails, v.Customer)
	}
	for _, a := range f.Addons {
		emails = append(emails, a.Owner)
	}
	ids, err := userIDs(ctx, authURL, token, emails)
	if err != nil {
		return err
	}

	added := map[string]int{}
	count := func(name string, created bool, err error) error {
		if err != nil {
			return fmt.Errorf("seed %s: %w", name, err)
		}
		if created {
			added[name]++
		}
		return nil
	}
	for _, k := range f.Categories {
		created, err := repo.SeedCategory(ctx, k)
		if err := count("kategori", created, err); err != nil {
			return err
		}
	}
	cats, err := repo.Categories(ctx, models.CategoryFilter{})
	if err != nil {
		return err
	}
	for _, s := range f.Spaces {
		i := slices.IndexFunc(cats, func(c models.Category) bool { return c.Slug == s.CategorySlug })
		if i < 0 {
			return fmt.Errorf("seed %q: kategori %q tidak ada", s.Slug, s.CategorySlug)
		}
		s.CategoryID = cats[i].ID
		_, err := repo.CreateSpace(ctx, ids[s.Owner], s.Slug, true, s.SpaceInput)
		created := !errors.Is(err, repository.ErrDuplicate)
		if !created {
			err = nil
		}
		if err := count("space", created, err); err != nil {
			return err
		}
		if created {
			added["room"] += len(s.Rooms)
		}
	}
	for _, a := range f.Addons {
		created, err := repo.SeedAddon(ctx, a.ID, ids[a.Owner], a.AddonInput, a.Spaces)
		if err := count("add-on", created, err); err != nil {
			return err
		}
	}
	for _, v := range f.Reviews {
		created, err := repo.SeedReview(ctx, v.ID, v.Space, ids[v.Customer], v.Rating, v.Comment, time.Now().AddDate(0, 0, -v.DaysAgo))
		if err := count("ulasan", created, err); err != nil {
			return err
		}
	}
	author := ids[f.Author]
	for _, b := range f.Banners {
		created, err := repo.SeedBanner(ctx, b.ID, author, b.BannerInput, simBannerWidth, simBannerHeight)
		if errors.Is(err, repository.ErrBannerLimit) {
			slog.Warn("banner simulasi dilewati karena kuota banner aktif penuh", "judul", b.Title)
			continue
		}
		if err := count("banner", created, err); err != nil {
			return err
		}
	}
	for _, p := range f.Posts {
		_, err := repo.CreatePost(ctx, author, p)
		created := !errors.Is(err, repository.ErrDuplicate)
		if !created {
			err = nil
		}
		if err := count("artikel", created, err); err != nil {
			return err
		}
	}
	for _, q := range f.FAQs {
		created, err := repo.SeedFAQ(ctx, q.ID, author, q.FAQInput)
		if err := count("faq", created, err); err != nil {
			return err
		}
	}
	for _, j := range f.Careers {
		created, err := repo.SeedCareer(ctx, j.ID, author, j.CareerInput)
		if err := count("lowongan", created, err); err != nil {
			return err
		}
	}
	slog.Info("seed simulasi selesai", "baru", added)
	return nil
}

// userIDs menanyakan ID akun simulasi ke auth-service. Semua email harus ada, supaya tidak ada data tanpa pemilik.
func userIDs(ctx context.Context, authURL, token string, emails []string) (map[string]string, error) {
	payload, err := json.Marshal(map[string][]string{"emails": emails})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, authURL+"/internal/user-ids", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(middleware.InternalHeader, token)
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth-service membalas %s", res.Status)
	}
	var body struct {
		Data map[string]string `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, err
	}
	for _, email := range emails {
		if body.Data[email] == "" {
			return nil, fmt.Errorf("akun %s belum ada; jalankan seed auth-service lebih dulu", email)
		}
	}
	return body.Data, nil
}
