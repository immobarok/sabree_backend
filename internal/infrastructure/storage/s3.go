package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNotConfigured = errors.New("object storage is not configured")
	safeFileChars    = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
)

type Store interface {
	IsConfigured() bool
	ProjectFileKey(projectID, fileID, filename string) string
	PresignPut(key, contentType string, ttl time.Duration) (string, error)
	PresignGet(key string, ttl time.Duration) (string, error)
	PutObject(ctx context.Context, key, contentType string, body []byte) error
}

type S3Store struct {
	endpoint  string
	region    string
	bucket    string
	accessKey string
	secretKey string
	client    *http.Client
}

func NewS3Store(endpoint, region, bucket, accessKey, secretKey string) *S3Store {
	if region == "" {
		region = "auto"
	}
	return &S3Store{
		endpoint:  strings.TrimRight(strings.TrimSpace(endpoint), "/"),
		region:    strings.TrimSpace(region),
		bucket:    strings.TrimSpace(bucket),
		accessKey: strings.TrimSpace(accessKey),
		secretKey: strings.TrimSpace(secretKey),
		client:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *S3Store) IsConfigured() bool {
	return s.endpoint != "" && s.bucket != "" && s.accessKey != "" && s.secretKey != ""
}

func (s *S3Store) ProjectFileKey(projectID, fileID, filename string) string {
	base := path.Base(strings.ReplaceAll(strings.TrimSpace(filename), "\\", "/"))
	safe := safeFileChars.ReplaceAllString(base, "_")
	safe = strings.Trim(safe, "._")
	if safe == "" {
		safe = "file"
	}
	return fmt.Sprintf("projects/%s/uploads/%s/%s", projectID, fileID, safe)
}

func (s *S3Store) PresignPut(key, contentType string, ttl time.Duration) (string, error) {
	return s.presign(http.MethodPut, key, contentType, ttl)
}

func (s *S3Store) PresignGet(key string, ttl time.Duration) (string, error) {
	return s.presign(http.MethodGet, key, "", ttl)
}

func (s *S3Store) PutObject(ctx context.Context, key, contentType string, body []byte) error {
	if !s.IsConfigured() {
		return ErrNotConfigured
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	objectURL, host, canonicalURI, err := s.objectTarget(key)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	payloadHash := sha256Hex(body)

	canonicalHeaders := fmt.Sprintf("content-type:%s\nhost:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n",
		contentType, host, payloadHash, amzDate)
	signedHeaders := "content-type;host;x-amz-content-sha256;x-amz-date"

	canonicalRequest := strings.Join([]string{
		http.MethodPut,
		canonicalURI,
		"",
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	scope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, s.region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	sig := hex.EncodeToString(hmacSHA256(signingKey(s.secretKey, dateStamp, s.region, "s3"), stringToSign))
	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.accessKey, scope, signedHeaders, sig)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, objectURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("Authorization", authHeader)

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("storage put failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}

func (s *S3Store) presign(method, key, contentType string, ttl time.Duration) (string, error) {
	if !s.IsConfigured() {
		return "", ErrNotConfigured
	}
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}

	objectURL, host, canonicalURI, err := s.objectTarget(key)
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	scope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, s.region)
	expires := strconv.Itoa(int(ttl.Seconds()))

	signedHeaders := "host"
	canonicalHeaders := fmt.Sprintf("host:%s\n", host)
	if method == http.MethodPut && contentType != "" {
		signedHeaders = "content-type;host"
		canonicalHeaders = fmt.Sprintf("content-type:%s\nhost:%s\n", contentType, host)
	}

	query := map[string]string{
		"X-Amz-Algorithm":     "AWS4-HMAC-SHA256",
		"X-Amz-Credential":    fmt.Sprintf("%s/%s", s.accessKey, scope),
		"X-Amz-Date":          amzDate,
		"X-Amz-Expires":       expires,
		"X-Amz-SignedHeaders": signedHeaders,
	}

	canonicalQuery := encodeSortedQuery(query)
	canonicalRequest := strings.Join([]string{
		method,
		canonicalURI,
		canonicalQuery,
		canonicalHeaders,
		signedHeaders,
		"UNSIGNED-PAYLOAD",
	}, "\n")

	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	sig := hex.EncodeToString(hmacSHA256(signingKey(s.secretKey, dateStamp, s.region, "s3"), stringToSign))
	return fmt.Sprintf("%s?%s&X-Amz-Signature=%s", objectURL, canonicalQuery, sig), nil
}

func (s *S3Store) objectTarget(key string) (objectURL, host, canonicalURI string, err error) {
	u, err := url.Parse(s.endpoint)
	if err != nil {
		return "", "", "", err
	}

	cleanKey := strings.TrimLeft(key, "/")
	segments := []string{s.bucket}
	for _, seg := range strings.Split(cleanKey, "/") {
		if seg != "" {
			segments = append(segments, encodeS3Segment(seg))
		}
	}
	canonicalURI = "/" + strings.Join(segments, "/")
	objectURL = fmt.Sprintf("%s://%s%s", u.Scheme, u.Host, canonicalURI)
	return objectURL, u.Host, canonicalURI, nil
}

func encodeSortedQuery(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, encodeS3Segment(k)+"="+encodeS3Segment(params[k]))
	}
	return strings.Join(parts, "&")
}

func encodeS3Segment(s string) string {
	escaped := url.QueryEscape(s)
	return strings.ReplaceAll(escaped, "+", "%20")
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func signingKey(secret, dateStamp, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secret), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	return hmacSHA256(kService, "aws4_request")
}
