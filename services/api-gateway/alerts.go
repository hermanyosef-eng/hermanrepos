package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	alertEvery    = 30 * time.Second
	alertWindow   = 5 * time.Minute
	alertCooldown = 15 * time.Minute
	alertDefault  = 5       // baris ERROR dalam alertWindow
	alertMaxRead  = 1 << 20 // per file per putaran; lonjakan yang lebih besar dibaca di putaran berikutnya
)

type logError struct {
	at      time.Time
	service string
	msg     string
}

// alerter membaca baris ERROR baru di semua file log service, lalu mengirim satu pesan kalau jumlahnya berulang.
type alerter struct {
	dir       string
	threshold int
	send      func(context.Context, string) error
	offsets   map[string]int64
	recent    []logError
	lastSent  time.Time
	started   bool // false selama putaran pertama
}

// startAlerts menyalakan peringatan kalau tujuannya diisi: ALERT_WEBHOOK_URL (Discord atau yang sejenis),
// atau TELEGRAM_BOT_TOKEN bersama TELEGRAM_CHAT_ID.
func startAlerts(ctx context.Context, dir string) {
	send := alertSender(os.Getenv("ALERT_WEBHOOK_URL"), os.Getenv("TELEGRAM_BOT_TOKEN"), os.Getenv("TELEGRAM_CHAT_ID"))
	if send == nil {
		return
	}
	threshold, err := strconv.Atoi(os.Getenv("ALERT_ERROR_THRESHOLD"))
	if err != nil || threshold < 1 {
		threshold = alertDefault
	}
	a := &alerter{dir: dir, threshold: threshold, send: send, offsets: map[string]int64{}}
	a.check(ctx, time.Now()) // Isi file yang sudah ada dilewati.
	go func() {
		tick := time.NewTicker(alertEvery)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-tick.C:
				a.check(ctx, now)
			}
		}
	}()
}

func alertSender(webhook, botToken, chatID string) func(context.Context, string) error {
	var target string
	var body func(string) any
	switch {
	case webhook != "":
		target, body = webhook, func(text string) any { return map[string]string{"content": text, "text": text} }
	case botToken != "" && chatID != "":
		target = "https://api.telegram.org/bot" + botToken + "/sendMessage"
		body = func(text string) any { return map[string]string{"chat_id": chatID, "text": text} }
	default:
		return nil
	}
	client := &http.Client{Timeout: 10 * time.Second}
	return func(ctx context.Context, text string) error {
		raw, err := json.Marshal(body(text))
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(raw))
		if err != nil {
			return errors.New("alamat peringatan tidak valid")
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			// Alamatnya memuat token, jadi tidak boleh ikut masuk log.
			var wrapped *url.Error
			if errors.As(err, &wrapped) {
				err = wrapped.Err
			}
			return err
		}
		defer res.Body.Close()
		if res.StatusCode >= http.StatusMultipleChoices {
			return fmt.Errorf("tujuan menjawab %d", res.StatusCode)
		}
		return nil
	}
}

func (a *alerter) check(ctx context.Context, now time.Time) {
	files, _ := filepath.Glob(filepath.Join(a.dir, "*.log"))
	for _, path := range files {
		a.read(path, now)
	}
	a.started = true
	a.recent = slices.DeleteFunc(a.recent, func(e logError) bool { return now.Sub(e.at) > alertWindow })
	if len(a.recent) < a.threshold || now.Sub(a.lastSent) < alertCooldown {
		return
	}
	if err := a.send(ctx, alertText(a.recent)); err != nil {
		slog.Warn("peringatan error tidak terkirim", "err", err) // Warn, supaya tidak memicu dirinya sendiri.
		return
	}
	a.lastSent, a.recent = now, nil
}

// read membaca baris utuh yang ditambahkan sejak putaran sebelumnya.
func (a *alerter) read(path string, now time.Time) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return
	}
	offset, known := a.offsets[path]
	switch {
	case !known && !a.started: // Saat baru menyala, isi lama tidak dihitung.
		a.offsets[path] = info.Size()
		return
	case info.Size() < offset: // File dirotasi.
		offset = 0
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return
	}
	r := bufio.NewReader(io.LimitReader(f, alertMaxRead))
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			break // Baris yang belum selesai ditulis dibaca lagi nanti.
		}
		offset += int64(len(line))
		var entry struct {
			Level   string `json:"level"`
			Service string `json:"service"`
			Msg     string `json:"msg"`
		}
		if json.Unmarshal(line, &entry) == nil && entry.Level == "ERROR" {
			a.recent = append(a.recent, logError{now, entry.Service, entry.Msg})
		}
	}
	a.offsets[path] = offset
}

// alertText hanya memuat nama service, jumlah, dan pesan tetapnya. Rincian error tetap di log.
func alertText(errs []logError) string {
	count := map[string]int{}
	for _, e := range errs {
		count[e.service+": "+e.msg]++
	}
	lines := make([]string, 0, len(count))
	for what, n := range count {
		lines = append(lines, fmt.Sprintf("%dx %s", n, what))
	}
	slices.Sort(lines)
	return fmt.Sprintf("LockinSpace: %d error dalam %d menit terakhir\n%s", len(errs), int(alertWindow.Minutes()), strings.Join(lines[:min(len(lines), 10)], "\n"))
}
