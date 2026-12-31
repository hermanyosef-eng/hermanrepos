package storage

import (
	"bytes"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeS3 meniru bagian API S3 yang dipakai. Tanda tangannya hanya dicek keberadaannya, tidak dihitung ulang.
func fakeS3(t *testing.T) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	files := map[string][]byte{}
	type object struct {
		Key, LastModified string
		Size              int
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=kunci/") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		bucket, name, _ := strings.Cut(strings.Trim(r.URL.Path, "/"), "/")
		data, ok := files[name]
		switch {
		case bucket != "media":
			w.WriteHeader(http.StatusNotFound)
		case name == "" && r.Method == http.MethodHead:
		case name == "":
			out := struct {
				XMLName  xml.Name `xml:"ListBucketResult"`
				Contents []object
			}{}
			for k, v := range files {
				if strings.HasPrefix(k, r.URL.Query().Get("prefix")) {
					out.Contents = append(out.Contents, object{k, time.Now().UTC().Format(time.RFC3339), len(v)})
				}
			}
			_ = xml.NewEncoder(w).Encode(out)
		case r.Method == http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			files[name] = body
			w.Header().Set("ETag", `"x"`)
		case r.Method == http.MethodDelete:
			delete(files, name)
			w.WriteHeader(http.StatusNoContent)
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		default:
			w.Header().Set("ETag", `"x"`)
			http.ServeContent(w, r, name, time.Now(), bytes.NewReader(data))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestProvider(t *testing.T) {
	local, err := NewLocal(t.TempDir())
	require.NoError(t, err)
	// Lewat https payload tidak dipecah; lewat http minio-go memakai chunk bertanda tangan, yang tetap memuat isi aslinya.
	remote, err := New(t.Context(), Options{Kind: "minio", Endpoint: fakeS3(t).URL, Region: "us-east-1", AccessKey: "kunci", SecretKey: "rahasia", Bucket: "media"})
	require.NoError(t, err)

	for name, p := range map[string]Provider{"local": local, "s3": remote} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			require.NoError(t, p.Put(ctx, "u1_a.png", strings.NewReader("isi file"), 8, "image/png"))
			require.NoError(t, p.Put(ctx, "u2_b.png", strings.NewReader("lain"), 4, "image/png"))

			f, err := p.Open(ctx, "u1_a.png")
			require.NoError(t, err)
			body, err := io.ReadAll(f)
			require.NoError(t, err)
			assert.Contains(t, string(body), "isi file")
			_, err = f.Seek(0, io.SeekStart)
			assert.NoError(t, err)
			require.NoError(t, f.Close())

			list, err := p.List(ctx, "u1_")
			require.NoError(t, err)
			require.Len(t, list, 1)
			assert.Equal(t, "u1_a.png", list[0].Name)
			assert.WithinDuration(t, time.Now(), list[0].Modified, time.Minute)

			for file, want := range map[string]bool{"u1_a.png": true, "tidak-ada.png": false} {
				ok, err := p.Exists(ctx, file)
				assert.NoError(t, err)
				assert.Equal(t, want, ok, file)
			}
			require.NoError(t, p.Delete(ctx, "u1_a.png"))
			_, err = p.Open(ctx, "u1_a.png")
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func TestLocalMenolakPathLain(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rahasia.txt"), []byte("x"), 0o600))
	l, err := NewLocal(filepath.Join(dir, "media"))
	require.NoError(t, err)
	for _, name := range []string{"../rahasia.txt", "", ".", "..", "a/b.png", filepath.Join(dir, "rahasia.txt")} {
		_, err := l.Open(t.Context(), name)
		assert.ErrorIs(t, err, ErrNotFound, name)
		assert.Error(t, l.Put(t.Context(), name, strings.NewReader("x"), 1, ""), name)
	}
}

func TestBucketDicekSaatStart(t *testing.T) {
	o := Options{Kind: "s3", Endpoint: fakeS3(t).URL, Region: "us-east-1", AccessKey: "kunci", SecretKey: "rahasia", Bucket: "tidak-ada"}
	_, err := New(t.Context(), o)
	assert.ErrorContains(t, err, "belum ada")
	o.Bucket, o.Endpoint = "media", "minio:9000"
	_, err = New(t.Context(), o)
	assert.ErrorContains(t, err, "S3_ENDPOINT")
}

func TestFromEnv(t *testing.T) {
	keys := map[string]string{"S3_ACCESS_KEY": "k", "S3_SECRET_KEY": "s", "S3_BUCKET": "b"}
	with := func(extra ...string) map[string]string {
		out := map[string]string{}
		for k, v := range keys {
			out[k] = v
		}
		for i := 0; i < len(extra); i += 2 {
			out[extra[i]] = extra[i+1]
		}
		return out
	}
	for name, tc := range map[string]struct {
		env      map[string]string
		endpoint string
		fails    string
	}{
		"kosong berarti local": {map[string]string{"UPLOAD_DIR": "/data"}, "", ""},
		"local tanpa folder":   {nil, "", "UPLOAD_DIR"},
		"s3":                   {with("STORAGE_PROVIDER", "s3", "S3_REGION", "ap-northeast-1"), "https://s3.ap-northeast-1.amazonaws.com", ""},
		"s3 tanpa region":      {with("STORAGE_PROVIDER", "s3"), "", "S3_REGION"},
		"s3 tanpa kunci":       {map[string]string{"STORAGE_PROVIDER": "s3", "S3_REGION": "x", "S3_BUCKET": "b", "S3_SECRET_KEY": "s"}, "", "S3_ACCESS_KEY"},
		"minio":                {with("STORAGE_PROVIDER", "minio", "S3_ENDPOINT", "http://minio:9000"), "http://minio:9000", ""},
		"minio tanpa endpoint": {with("STORAGE_PROVIDER", "minio"), "", "S3_ENDPOINT"},
		"gcs":                  {with("STORAGE_PROVIDER", "gcs"), "https://storage.googleapis.com", ""},
		"tidak dikenal":        {map[string]string{"STORAGE_PROVIDER": "ftp"}, "", "STORAGE_PROVIDER"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, k := range []string{"STORAGE_PROVIDER", "S3_ENDPOINT", "S3_REGION", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET", "UPLOAD_DIR"} {
				t.Setenv(k, tc.env[k])
			}
			o, err := FromEnv("UPLOAD_DIR", "S3_BUCKET")
			if tc.fails != "" {
				assert.ErrorContains(t, err, tc.fails)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.endpoint, o.Endpoint)
		})
	}
}

func TestStorageSamaDiSemuaService(t *testing.T) {
	for _, file := range []string{"storage.go", "s3.go", "storage_test.go"} {
		mine, err := os.ReadFile(file)
		require.NoError(t, err)
		for _, service := range []string{"auth-service", "space-service", "booking-service"} {
			other, err := os.ReadFile(filepath.Join("..", "..", "..", service, "internal", "storage", file))
			require.NoError(t, err)
			assert.Equal(t, string(mine), string(other), "%s di %s berbeda", file, service)
		}
	}
}
