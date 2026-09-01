package storage

import (
	"context"
	"fmt"
	"mime/multipart"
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
	r, err := file.Open()
	if err != nil {
		return "", err
	}
	defer r.Close()
	ext := strings.ToLower(filepath.Ext(file.Filename))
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
