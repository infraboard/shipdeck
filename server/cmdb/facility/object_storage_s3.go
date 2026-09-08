package facility

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/infraboard/mcube/v2/exception"
)

func (a *ObjectStorageAccess) newS3Client(endpoint string) (*s3.Client, error) {
	if a == nil {
		return nil, exception.NewBadRequest("object storage access is required")
	}
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil, exception.NewBadRequest("s3 endpoint is required")
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		// 允许 host:port 无 scheme → 默认 http
		if !strings.Contains(endpoint, "://") {
			endpoint = "http://" + endpoint
			u, err = url.Parse(endpoint)
		}
		if err != nil || u == nil || u.Host == "" {
			return nil, exception.NewBadRequest("invalid s3 endpoint: %s", endpoint)
		}
	}
	base := strings.TrimRight(u.Scheme+"://"+u.Host, "/")

	cfg := aws.Config{
		Region:      a.Region,
		Credentials: credentials.NewStaticCredentialsProvider(a.AccessKey, a.SecretKey, ""),
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(base)
		o.UsePathStyle = a.ForcePathStyle
	})
	return client, nil
}

// PresignPut 为 Agent 签发 PUT（Host = AgentEndpoint）。
func (a *ObjectStorageAccess) PresignPut(ctx context.Context, bucket, key, contentType string, ttl time.Duration) (string, http.Header, error) {
	client, err := a.newS3Client(a.AgentEndpoint)
	if err != nil {
		return "", nil, err
	}
	if ttl <= 0 {
		ttl = time.Duration(a.PresignPutTTL) * time.Second
	}
	presigner := s3.NewPresignClient(client)
	in := &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}
	if strings.TrimSpace(contentType) != "" {
		in.ContentType = aws.String(contentType)
	}
	out, err := presigner.PresignPutObject(ctx, in, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", nil, exception.NewInternalServerError("presign PUT failed: %s", err)
	}
	hdr := http.Header{}
	for k, vs := range out.SignedHeader {
		for _, v := range vs {
			hdr.Add(k, v)
		}
	}
	if strings.TrimSpace(contentType) != "" && hdr.Get("Content-Type") == "" {
		hdr.Set("Content-Type", contentType)
	}
	return out.URL, hdr, nil
}

// PresignGet 为浏览器签发 GET（Host = ControlEndpoint）。
func (a *ObjectStorageAccess) PresignGet(ctx context.Context, bucket, key string, ttl time.Duration) (string, error) {
	client, err := a.newS3Client(a.ControlEndpoint)
	if err != nil {
		return "", err
	}
	if ttl <= 0 {
		ttl = time.Duration(a.PresignGetTTL) * time.Second
	}
	presigner := s3.NewPresignClient(client)
	out, err := presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", exception.NewInternalServerError("presign GET failed: %s", err)
	}
	return out.URL, nil
}

// GetObject 控制面拉取对象（endpoint = ControlEndpoint）。
func (a *ObjectStorageAccess) GetObject(ctx context.Context, bucket, key string) (body io.ReadCloser, contentType string, contentLength int64, err error) {
	client, err := a.newS3Client(a.ControlEndpoint)
	if err != nil {
		return nil, "", 0, err
	}
	out, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, "", 0, exception.NewInternalServerError(
			"报告存于环境设施，当前无法拉取（GetObject）: %s", err,
		)
	}
	ct := ""
	if out.ContentType != nil {
		ct = *out.ContentType
	}
	var n int64
	if out.ContentLength != nil {
		n = *out.ContentLength
	}
	return out.Body, ct, n, nil
}
