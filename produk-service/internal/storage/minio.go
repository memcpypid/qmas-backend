package storage

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	client *minio.Client
	bucket string
}

func (s *Client) Healthy(ctx context.Context) bool {
	ok, err := s.client.BucketExists(ctx, s.bucket)
	return err == nil && ok
}

func New(endpoint, accessKey, secretKey, bucket string, secure bool) (*Client, error) {
	cli, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(accessKey, secretKey, ""), Secure: secure})
	if err != nil {
		return nil, err
	}
	s := &Client{client: cli, bucket: bucket}
	ctx := context.Background()
	exists, err := cli.BucketExists(ctx, bucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err = cli.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			if exists, _ = cli.BucketExists(ctx, bucket); !exists {
				return nil, err
			}
		}
	}
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::%s/*"]}]}`, bucket)
	if err = cli.SetBucketPolicy(ctx, bucket, policy); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Client) Upload(ctx context.Context, dir string, file *multipart.FileHeader) (string, error) {
	if file.Size > 5<<20 {
		return "", fmt.Errorf("ukuran file maksimal 5 MB")
	}
	r, err := file.Open()
	if err != nil {
		return "", err
	}
	defer r.Close()
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExt := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowedExt[ext] {
		return "", fmt.Errorf("format file harus jpg, jpeg, png, atau webp")
	}
	header := make([]byte, 512)
	n, _ := r.Read(header)
	_, _ = r.Seek(0, 0)
	allowedMIME := map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}
	if !allowedMIME[http.DetectContentType(header[:n])] {
		return "", fmt.Errorf("isi file bukan gambar yang didukung")
	}
	object := dir + "/" + uuid.NewString() + ext
	_, err = s.client.PutObject(ctx, s.bucket, object, r, file.Size, minio.PutObjectOptions{ContentType: file.Header.Get("Content-Type")})
	if err != nil {
		return "", err
	}
	return "/storage/" + object, nil
}

func (s *Client) DeleteURL(ctx context.Context, url string) error {
	object := strings.TrimPrefix(url, "/storage/")
	if object == url || object == "" {
		return nil
	}
	return s.client.RemoveObject(ctx, s.bucket, object, minio.RemoveObjectOptions{})
}

func (s *Client) UploadPath(ctx context.Context, dir, path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(path))
	object := dir + "/" + uuid.NewString() + ext
	_, err = s.client.FPutObject(ctx, s.bucket, object, path, minio.PutObjectOptions{ContentType: mimeByExt(ext)})
	if err != nil {
		return "", err
	}
	_ = info
	return "/storage/" + object, nil
}

func mimeByExt(ext string) string {
	if ext == ".png" {
		return "image/png"
	}
	if ext == ".webp" {
		return "image/webp"
	}
	return "image/jpeg"
}
