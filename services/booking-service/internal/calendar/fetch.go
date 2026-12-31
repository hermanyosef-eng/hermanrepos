package calendar

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// Alamat iCal ditulis owner, jadi diperlakukan sebagai masukan tidak tepercaya: hanya https ke alamat publik, dengan batas
// waktu dan ukuran. IP diperiksa saat menyambung, sehingga DNS dan redirect tidak bisa mengarahkan ke jaringan dalam.
const maxBytes = 2 << 20

var ErrURL = errors.New("alamat kalender tidak valid")

var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// CleanURL menerima https:// atau webcal://.
func CleanURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || len(raw) > 1000 {
		return "", ErrURL
	}
	if u.Scheme == "webcal" {
		u.Scheme = "https"
	}
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return "", ErrURL
	}
	if ip, err := netip.ParseAddr(u.Hostname()); (err == nil && !public(ip)) || u.Hostname() == "localhost" {
		return "", ErrURL
	}
	return u.String(), nil
}

func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !cgnat.Contains(ip)
}

var client = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{Timeout: 5 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
			ip, err := netip.ParseAddrPort(address)
			if err != nil || !public(ip.Addr()) {
				return ErrURL
			}
			return nil
		}}).DialContext,
		TLSHandshakeTimeout: 5 * time.Second,
		DisableKeepAlives:   true,
	},
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 3 || r.URL.Scheme != "https" {
			return ErrURL
		}
		return nil
	},
}

// Fetch mengunduh isi kalender dari alamat yang sudah lolos CleanURL.
func Fetch(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, ErrURL
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, ErrURL // Pesan asli memuat alamat rahasia kalender; jangan sampai masuk log.
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil || res.StatusCode != http.StatusOK || len(body) > maxBytes {
		return nil, ErrURL
	}
	return body, nil
}
