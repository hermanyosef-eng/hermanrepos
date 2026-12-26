package geoip

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	gateway      = "172.18.0.9:41000"
	indonesianIP = "36.64.0.1"
	australianIP = "1.128.0.1"
)

// testDB membuat file .mmdb kecil dengan susunan yang sama dengan GeoLite2-Country.
func testDB(t *testing.T) string {
	t.Helper()
	w, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "GeoLite2-Country", RecordSize: 24})
	require.NoError(t, err)
	for cidr, code := range map[string]string{"36.64.0.0/11": "ID", "1.128.0.0/11": "AU", "2400::/12": "JP"} {
		_, network, err := net.ParseCIDR(cidr)
		require.NoError(t, err)
		require.NoError(t, w.Insert(network, mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String(code)}}))
	}
	path := filepath.Join(t.TempDir(), "country.mmdb")
	f, err := os.Create(path)
	require.NoError(t, err)
	_, err = w.WriteTo(f)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	return path
}

func detector(t *testing.T, o Options) *Detector {
	t.Helper()
	d, err := New(o)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, d.Close()) })
	return d
}

func request(remote string, headers ...string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = remote
	for i := 0; i < len(headers); i += 2 {
		r.Header.Add(headers[i], headers[i+1])
	}
	return r
}

func TestHeaderProxyTepercaya(t *testing.T) {
	d := detector(t, Options{TrustHeaders: true, DBPath: testDB(t)})
	forwarded := []string{"X-Forwarded-For", australianIP}
	for _, tc := range []struct {
		name, want string
		headers    []string
	}{
		{"Cloudflare", "ID", []string{"CF-IPCountry", "ID"}},
		{"Vercel", "JP", []string{"X-Vercel-IP-Country", "jp"}},
		{"proxy sendiri", "US", []string{"X-Geo-Country", " us "}},
		{"Cloudflare diutamakan", "ID", []string{"X-Geo-Country", "JP", "X-Vercel-IP-Country", "AU", "CF-IPCountry", "ID"}},
		{"negara tidak dikenal memakai IP", "AU", []string{"CF-IPCountry", "XX"}},
		{"Tor memakai IP", "AU", []string{"CF-IPCountry", "T1"}},
		{"nilai aneh memakai IP", "AU", []string{"CF-IPCountry", "ID' OR 1=1"}},
		{"nilai ganda memakai IP", "AU", []string{"CF-IPCountry", "JP", "CF-IPCountry", "ID"}},
		{"tanpa header memakai IP", "AU", nil},
	} {
		assert.Equal(t, tc.want, d.Detect(request(gateway, append(tc.headers, forwarded...)...)), tc.name)
	}
}

func TestHeaderKlienDiabaikanTanpaProxyTepercaya(t *testing.T) {
	d := detector(t, Options{DBPath: testDB(t)})
	for _, name := range Headers {
		assert.Equal(t, "ID", d.Detect(request(gateway, name, "AU", "X-Forwarded-For", indonesianIP)), name)
	}
}

func TestLookupIP(t *testing.T) {
	d := detector(t, Options{DBPath: testDB(t)})
	for _, tc := range []struct{ name, want, remote, forwarded string }{
		{"langsung", "ID", indonesianIP + ":1", ""},
		{"lewat gateway", "AU", gateway, australianIP},
		{"IPv6", "JP", "[2400::1]:1", ""},
		{"IPv4 dalam IPv6", "ID", "[::ffff:" + indonesianIP + "]:1", ""},
		{"yang dipercaya alamat terakhir", "ID", gateway, australianIP + ", " + indonesianIP},
		{"X-Forwarded-For dari internet diabaikan", "ID", indonesianIP + ":1", australianIP},
		{"IP di luar database", "", "8.8.8.8:1", ""},
		{"X-Forwarded-For rusak", "", gateway, "bukan-ip"},
	} {
		headers := []string{}
		if tc.forwarded != "" {
			headers = []string{"X-Forwarded-For", tc.forwarded}
		}
		assert.Equal(t, tc.want, d.Detect(request(tc.remote, headers...)), tc.name)
	}
}

func TestJaringanLokalMemakaiNegaraBawaan(t *testing.T) {
	remotes := []string{"127.0.0.1:1", "[::1]:1", "192.168.1.20:1", "10.0.0.4:1", gateway}
	for dev, want := range map[string]string{"": "ID", "au": "AU", "JP": "JP"} {
		d := detector(t, Options{DevCountry: dev, DBPath: testDB(t)})
		for _, remote := range remotes {
			assert.Equal(t, want, d.Detect(request(remote)), remote)
		}
	}
	assert.Empty(t, detector(t, Options{DevCountry: "AU"}).Detect(request(indonesianIP+":1")), "IP publik tidak memakai negara bawaan")
}

func TestKonfigurasiSalah(t *testing.T) {
	_, err := New(Options{DevCountry: "Indonesia"})
	assert.ErrorContains(t, err, "DEV_DEFAULT_COUNTRY")
	_, err = New(Options{DBPath: filepath.Join(t.TempDir(), "tidak-ada.mmdb")})
	assert.ErrorContains(t, err, "GEOIP_DB_PATH")
}

func TestModeRegionalMengabaikanAsalPengunjung(t *testing.T) {
	d, err := New(Options{Fixed: "AU", TrustHeaders: true})
	require.NoError(t, err)
	assert.Equal(t, "AU", d.Detect(request(indonesianIP+":1", "CF-IPCountry", "ID")))
}
