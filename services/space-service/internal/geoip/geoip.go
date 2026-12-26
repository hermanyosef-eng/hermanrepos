// Package geoip menentukan negara pengunjung dari header proxy atau alamat IP.
package geoip

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/oschwald/maxminddb-golang/v2"
)

const (
	contextKey     = "detected_country"
	defaultCountry = "ID"
)

// Headers diisi CDN atau reverse proxy, diurutkan dari yang diutamakan. api-gateway dan frontend memakai daftar yang sama.
var Headers = []string{"CF-IPCountry", "X-Vercel-IP-Country", "X-Geo-Country"}

var iso2 = regexp.MustCompile(`^[A-Z]{2}$`)

type Options struct {
	// TrustHeaders hanya boleh true kalau semua request lewat proxy yang menimpa Headers; selain itu siapa pun bisa mengisinya.
	TrustHeaders bool
	// DBPath adalah file GeoLite2 (.mmdb). Kosong berarti negara tidak dicari dari IP.
	DBPath string
	// Fixed diisi di mode regional: semua pengunjung dianggap dari negara deployment, karena space negara lain memang tidak ada di sana.
	Fixed string
	// DevCountry dipakai untuk localhost dan jaringan lokal. Kosong berarti ID.
	DevCountry string
}

type Detector struct {
	fixed string
	trust bool
	dev   string
	db    *maxminddb.Reader
}

func New(o Options) (*Detector, error) {
	if o.Fixed != "" {
		return &Detector{fixed: o.Fixed}, nil
	}
	d := &Detector{trust: o.TrustHeaders, dev: strings.ToUpper(strings.TrimSpace(o.DevCountry))}
	if d.dev == "" {
		d.dev = defaultCountry
	}
	if !iso2.MatchString(d.dev) {
		return nil, fmt.Errorf("DEV_DEFAULT_COUNTRY harus kode negara dua huruf, misalnya ID")
	}
	if o.DBPath == "" {
		return d, nil
	}
	db, err := maxminddb.Open(o.DBPath)
	if err != nil {
		return nil, fmt.Errorf("GEOIP_DB_PATH tidak bisa dibaca: %w", err)
	}
	d.db = db
	return d, nil
}

func (d *Detector) Close() error {
	if d.db == nil {
		return nil
	}
	return d.db.Close()
}

// Detect mengembalikan kode ISO dua huruf, atau kosong kalau negaranya tidak diketahui.
func (d *Detector) Detect(r *http.Request) string {
	if d.fixed != "" {
		return d.fixed
	}
	if d.trust {
		for _, name := range Headers {
			// Nilai ganda berarti proxy menambahkan, bukan menimpa, jadi salah satunya bisa berasal dari klien.
			if v := r.Header.Values(name); len(v) == 1 {
				if code := normalize(v[0]); code != "" {
					return code
				}
			}
		}
	}
	ip := clientIP(r)
	switch {
	case !ip.IsValid():
		return ""
	case local(ip):
		return d.dev
	case d.db == nil:
		return ""
	}
	var code string
	if err := d.db.Lookup(ip).DecodePath(&code, "country", "iso_code"); err != nil {
		slog.Error("lookup GeoIP gagal", "err", err)
		return ""
	}
	return normalize(code)
}

// normalize membuang nilai yang bukan negara. Cloudflare mengirim XX untuk IP yang tidak dikenal dan T1 untuk Tor.
func normalize(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "XX" || !iso2.MatchString(code) {
		return ""
	}
	return code
}

// clientIP memakai X-Forwarded-For hanya dari jaringan internal, yaitu api-gateway, yang selalu menulis ulang header itu.
func clientIP(r *http.Request) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := parse(host)
	if v := r.Header.Values("X-Forwarded-For"); peer.IsValid() && local(peer) && len(v) > 0 {
		hops := strings.Split(v[len(v)-1], ",")
		return parse(hops[len(hops)-1])
	}
	return peer
}

func parse(s string) netip.Addr {
	ip, _ := netip.ParseAddr(strings.TrimSpace(s))
	return ip.Unmap().WithZone("")
}

func local(ip netip.Addr) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
}

// GeoIPMiddleware menyimpan negara pengunjung sebagai detected_country di context request.
func GeoIPMiddleware(d *Detector) gin.HandlerFunc {
	return func(c *gin.Context) { c.Set(contextKey, d.Detect(c.Request)) }
}

// Country membaca hasil GeoIPMiddleware. Kosong berarti tidak diketahui, dan tidak ada space yang boleh ditampilkan.
func Country(c *gin.Context) string { return c.GetString(contextKey) }
