package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"adsserver-go/internal/config"
	"adsserver-go/pkg/logger"
)

type StorageService interface {
	Upload(ctx context.Context, fileName string, contentType string, content []byte) (string, error)
}

type S3Storage struct {
	cfg *config.Config
}

func NewStorageService(cfg *config.Config) StorageService {
	return &S3Storage{cfg: cfg}
}

func (s *S3Storage) Upload(ctx context.Context, fileName string, contentType string, content []byte) (string, error) {
	// 1. If S3 credentials provided, upload to S3 / MinIO via AWS Signature V4 REST API
	if s.cfg.S3AccessKey != "" && s.cfg.S3SecretKey != "" {
		return s.uploadToS3(ctx, fileName, contentType, content)
	}

	// 2. Local File Fallback for local development / testing
	return s.saveToLocalStatic(fileName, content)
}

func (s *S3Storage) uploadToS3(ctx context.Context, fileName string, contentType string, content []byte) (string, error) {
	endpoint := s.cfg.S3Endpoint
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://s3.%s.amazonaws.com", s.cfg.S3Region)
	}

	uploadURL := fmt.Sprintf("%s/%s/%s", strings.TrimRight(endpoint, "/"), s.cfg.S3Bucket, fileName)
	req, err := http.NewRequestWithContext(ctx, "PUT", uploadURL, bytes.NewReader(content))
	if err != nil {
		return "", fmt.Errorf("failed to create S3 request: %w", err)
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-amz-acl", "public-read")

	// Sign request with AWS SigV4
	now := time.Now().UTC()
	s.signV4(req, content, now)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute S3 request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		logger.Warn("S3 upload returned non-2xx status", "status", resp.StatusCode, "body", string(bodyBytes))
		// Fallback to local storage if S3 endpoint is un-reachable in local dev
		return s.saveToLocalStatic(fileName, content)
	}

	return uploadURL, nil
}

func (s *S3Storage) saveToLocalStatic(fileName string, content []byte) (string, error) {
	dir := filepath.Join("web", "static", "uploads")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload dir: %w", err)
	}
	path := filepath.Join(dir, fileName)
	if err := os.WriteFile(path, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write upload file: %w", err)
	}

	baseURL := s.cfg.BaseTrackURL
	return fmt.Sprintf("%s/uploads/%s", strings.TrimRight(baseURL, "/"), fileName), nil
}

func (s *S3Storage) signV4(req *http.Request, payload []byte, t time.Time) {
	dateStamp := t.Format("20060102")
	amzDate := t.Format("20060102T150405Z")

	req.Header.Set("x-amz-date", amzDate)

	payloadHash := sha256.Sum256(payload)
	payloadHashHex := hex.EncodeToString(payloadHash[:])
	req.Header.Set("x-amz-content-sha256", payloadHashHex)

	u, _ := url.Parse(req.URL.String())
	canonicalURI := u.Path
	canonicalQuery := u.RawQuery

	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", u.Host, payloadHashHex, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"

	canonicalReq := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s", req.Method, canonicalURI, canonicalQuery, canonicalHeaders, signedHeaders, payloadHashHex)

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, s.cfg.S3Region)
	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", amzDate, credentialScope, hex.EncodeToString(sha256Hash([]byte(canonicalReq))))

	signingKey := getSignatureKey(s.cfg.S3SecretKey, dateStamp, s.cfg.S3Region, "s3")
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s", s.cfg.S3AccessKey, credentialScope, signedHeaders, signature)
	req.Header.Set("Authorization", authHeader)
}

func sha256Hash(in []byte) []byte {
	h := sha256.Sum256(in)
	return h[:]
}

func hmacSHA256(key []byte, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

func getSignatureKey(key, dateStamp, regionName, serviceName string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+key), []byte(dateStamp))
	kRegion := hmacSHA256(kDate, []byte(regionName))
	kService := hmacSHA256(kRegion, []byte(serviceName))
	kSigning := hmacSHA256(kService, []byte("aws4_request"))
	return kSigning
}
