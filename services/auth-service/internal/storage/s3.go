package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// s3 dipakai untuk AWS S3, MinIO, dan Google Cloud Storage. Bucket-nya cukup privat:
// file selalu dibaca lewat service, jadi aturan aksesnya sama dengan penyimpanan lokal.
type s3 struct {
	client *minio.Client
	bucket string
}

func newS3(ctx context.Context, o Options) (*s3, error) {
	u, err := url.Parse(o.Endpoint)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("S3_ENDPOINT harus URL lengkap, misalnya https://s3.ap-southeast-3.amazonaws.com")
	}
	client, err := minio.New(u.Host, &minio.Options{Creds: credentials.NewStaticV4(o.AccessKey, o.SecretKey, ""),
		Secure: u.Scheme == "https", Region: o.Region, MaxRetries: 3})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	ok, err := client.BucketExists(ctx, o.Bucket)
	if err != nil {
		return nil, fmt.Errorf("bucket %s tidak bisa dibuka: %w", o.Bucket, err)
	}
	if !ok {
		return nil, fmt.Errorf("bucket %s belum ada; buat dulu sebagai bucket privat", o.Bucket)
	}
	return &s3{client, o.Bucket}, nil
}

func (s *s3) Put(ctx context.Context, name string, r io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(ctx, s.bucket, name, r, size, minio.PutObjectOptions{ContentType: contentType})
	return err
}

func (s *s3) Open(ctx context.Context, name string) (File, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, name, minio.GetObjectOptions{})
	if err != nil {
		return File{}, gone(err)
	}
	info, err := obj.Stat() // GetObject baru menghubungi server di sini.
	if err != nil {
		return File{}, errors.Join(gone(err), obj.Close())
	}
	return File{obj, info.LastModified}, nil
}

func (s *s3) Exists(ctx context.Context, name string) (bool, error) {
	_, err := s.client.StatObject(ctx, s.bucket, name, minio.StatObjectOptions{})
	if err = gone(err); errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (s *s3) Delete(ctx context.Context, name string) error {
	return gone(s.client.RemoveObject(ctx, s.bucket, name, minio.RemoveObjectOptions{}))
}

func (s *s3) List(ctx context.Context, prefix string) ([]Info, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var out []Info
	for o := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Prefix: prefix}) {
		if o.Err != nil {
			return nil, o.Err
		}
		out = append(out, Info{o.Key, o.LastModified})
	}
	return out, nil
}

func gone(err error) error {
	if err != nil && minio.ToErrorResponse(err).StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	return err
}
