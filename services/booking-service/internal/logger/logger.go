// Package logger menulis log JSON ke stdout dan ke file yang dirotasi. File di folder ini sama persis di semua service
// (dijaga TestLoggerSamaDiSemuaService).
package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	maxSizeMB  = 10
	maxBackups = 7
	hidden     = "[REDACTED]"
)

// Dir adalah folder bersama semua service. Tiap service hanya menulis filenya sendiri, supaya rotasinya tidak saling merusak.
func Dir() string {
	if d := os.Getenv("LOG_DIR"); d != "" {
		return d
	}
	return "logs"
}

// FileName adalah nama file log sebuah service. Arsipnya bernama <service>-<waktu rotasi>.log.gz.
func FileName(service string) string { return service + ".log" }

// Setup memasang logger bawaan; service tercantum di setiap baris dan menjadi nama filenya. LOG_LEVEL: debug, info (bawaan), warn, error.
// Kalau filenya tidak bisa ditulis, service tetap berjalan dan log hanya ke stdout.
func Setup(service string) {
	var level slog.Level
	_ = level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL")))
	file, err := openFile(Dir(), service)
	if err != nil {
		slog.SetDefault(New(os.Stdout, service, level))
		slog.Warn("file log tidak bisa ditulis, log hanya ke stdout", "error", err)
		return
	}
	slog.SetDefault(New(io.MultiWriter(os.Stdout, file), service, level))
}

func openFile(dir, service string) (io.WriteCloser, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, FileName(service))
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return &lumberjack.Logger{Filename: path, MaxSize: maxSizeMB, MaxBackups: maxBackups, Compress: true}, nil
}

func New(w io.Writer, service string, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: clean})).With("service", service)
}

// clean berlaku untuk semua baris log, di stdout maupun di file.
func clean(groups []string, a slog.Attr) slog.Attr {
	if a.Key == "err" {
		a.Key = "error"
	}
	if isSecret(a.Key) {
		return slog.String(a.Key, hidden)
	}
	switch a.Value.Kind() {
	case slog.KindTime:
		a.Value = slog.TimeValue(a.Value.Time().UTC())
	case slog.KindString:
		a.Value = slog.StringValue(scrub(a.Value.String()))
	case slog.KindAny:
		if _, ok := a.Value.Any().(slog.Level); !ok {
			a.Value = slog.StringValue(scrub(fmt.Sprintf("%+v", a.Value.Any())))
		}
	}
	return a
}

var secretWords = []string{"password", "passwd", "secret", "token", "jwt", "cookie", "authorization", "apikey", "credential"}

func isSecret(key string) bool {
	key = strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(key))
	return key == "otp" || key == "code" || slices.ContainsFunc(secretWords, func(w string) bool { return strings.Contains(key, w) })
}

var scrubbers = []struct {
	pattern *regexp.Regexp
	with    string
}{
	{regexp.MustCompile(`eyJ[\w-]+\.[\w-]+\.[\w-]*`), hidden},                          // JWT
	{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[\w.~+/=-]+`), "$1 " + hidden},         // isi header Authorization
	{regexp.MustCompile(`(://[^/\s:@]*:)[^@\s/]+@`), "$1" + hidden + "@"},              // password di URL koneksi
	{regexp.MustCompile(`(?i)([\w-]*(?:password|passwd|secret|token|jwt|cookie|authorization|api[_-]?key|credential)[\w-]*["']?\s*[:=]\s*)(?:(?:bearer|basic)\s+)?(?:"[^"]*"|'[^']*'|[^\s&,;}"']+)`), "$1" + hidden},
	{regexp.MustCompile(`([\w.+-])[\w.+-]*@([\w-]+\.[\w.-]+)`), "$1***@$2"}, // alamat email
	{regexp.MustCompile(`\+\d{8,15}\b`), hidden},                               // nomor telepon
}

func scrub(s string) string {
	for _, r := range scrubbers {
		s = r.pattern.ReplaceAllString(s, r.with)
	}
	return s
}
