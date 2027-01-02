package services

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"lockinspace/auth-service/internal/logger"
)

// maxLogBytes di atas ukuran rotasi (10 MB), untuk menahan arsip yang rusak.
const maxLogBytes = 32 << 20

// LogServices adalah daftar tetap, jadi tidak ada bagian path yang berasal dari request.
var LogServices = []string{"api-gateway", "auth-service", "space-service", "booking-service", "inbox-service"}

// Logs membaca file log service di LogServices. Tidak ada fungsi untuk mengubah atau menghapusnya.
type Logs struct{ dir string }

func NewLogs(dir string) *Logs { return &Logs{dir} }

// LogFilter: Service dan Level kosong berarti semua. From dan To nol berarti log terbaru saja, tanpa arsip lama.
type LogFilter struct {
	Service, Level, Query string
	From, To     time.Time
	Limit        int
}

type logLine struct {
	Time      time.Time `json:"time"`
	Msg       string    `json:"msg"`
	Path      string    `json:"path"`
	RequestID string    `json:"request_id"`
	Error     string    `json:"error"`
	raw       json.RawMessage
}

// Find mengembalikan baris log yang cocok, dari yang terbaru.
func (l *Logs) Find(f LogFilter) ([]json.RawMessage, error) {
	f.Query = strings.ToLower(f.Query)
	var found []logLine
	for _, service := range LogServices {
		if f.Service != "" && f.Service != service {
			continue
		}
		lines, err := l.search(service, f)
		if err != nil {
			return nil, err
		}
		found = append(found, lines...)
	}
	slices.SortStableFunc(found, func(a, b logLine) int { return b.Time.Compare(a.Time) })
	out := make([]json.RawMessage, 0, min(len(found), f.Limit))
	for _, line := range found[:cap(out)] {
		out = append(out, line.raw)
	}
	return out, nil
}

// search membaca file log sebuah service lalu arsipnya, dari yang terbaru, sampai Limit terpenuhi.
func (l *Logs) search(service string, f LogFilter) (found []logLine, err error) {
	for _, path := range logFiles(l.dir, service, f.From) {
		content, err := readLog(path)
		if errors.Is(err, fs.ErrNotExist) { // Service belum pernah jalan, atau filenya baru saja dirotasi.
			continue
		}
		if err != nil {
			return nil, err
		}
		for len(content) > 0 && len(found) < f.Limit {
			content = bytes.TrimRight(content, "\n")
			i := bytes.LastIndexByte(content, '\n') + 1
			raw := content[i:]
			content = content[:i]
			if f.Level != "" && !bytes.Contains(raw, []byte(`"level":"`+f.Level+`"`)) {
				continue
			}
			line := logLine{raw: raw}
			if json.Unmarshal(raw, &line) != nil || !f.To.IsZero() && !line.Time.Before(f.To) {
				continue
			}
			if line.Time.Before(f.From) {
				return found, nil
			}
			if f.Query == "" || slices.ContainsFunc([]string{line.Msg, line.Path, line.RequestID, line.Error}, func(s string) bool {
				return strings.Contains(strings.ToLower(s), f.Query)
			}) {
				found = append(found, line)
			}
		}
	}
	return found, nil
}

// logFiles mengurutkan file log sebuah service dan arsipnya dari yang terbaru. Nama arsip memuat waktu rotasinya (auth-service-2026-12-27T03-04-05.000.log.gz),
// jadi arsip yang ditutup sebelum from tidak perlu dibuka. Tanpa from, hanya arsip terbaru yang ikut dibaca.
func logFiles(dir, service string, from time.Time) []string {
	files := []string{filepath.Join(dir, logger.FileName(service))}
	backups, _ := filepath.Glob(filepath.Join(dir, service+"-*.log*"))
	slices.Sort(backups)
	slices.Reverse(backups)
	last := ""
	for _, path := range backups {
		stamp := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), service+"-"), ".gz"), ".log")
		rotated, err := time.Parse("2006-01-02T15-04-05.000", stamp)
		if err != nil || rotated.Before(from) {
			continue
		}
		if stamp == last { // Arsip sedang dikompres: .log masih utuh, .gz belum selesai.
			files[len(files)-1] = path
			continue
		}
		if from.IsZero() && last != "" {
			break
		}
		files, last = append(files, path), stamp
	}
	return files
}

func readLog(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		z, err := gzip.NewReader(f)
		if err != nil {
			return nil, err
		}
		defer z.Close()
		r = z
	}
	return io.ReadAll(io.LimitReader(r, maxLogBytes))
}
