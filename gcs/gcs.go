package gcs

import (
	"context"
	"io"

	"cloud.google.com/go/storage"
)

type Client struct {
	projectID string
	bucket    string
	client    *storage.Client
}

func New(ctx context.Context, projectID, bucket string) (*Client, error) {
	c, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	return &Client{
		projectID: projectID,
		bucket:    bucket,
		client:    c,
	}, nil
}

func (c *Client) Upload(ctx context.Context, objectName string, r io.Reader) (string, error) {
	w := c.client.Bucket(c.bucket).Object(objectName).NewWriter(ctx)
	defer w.Close()

	if _, err := io.Copy(w, r); err != nil {
		return "", err
	}

	return objectName, nil
}

func (c *Client) Download(ctx context.Context, objectName string) (*storage.Reader, error) {
	return c.client.Bucket(c.bucket).Object(objectName).NewReader(ctx)
}

func (c *Client) Delete(ctx context.Context, objectName string) error {
	return c.client.Bucket(c.bucket).Object(objectName).Delete(ctx)
}

func (c *Client) Close() error {
	return c.client.Close()
}
