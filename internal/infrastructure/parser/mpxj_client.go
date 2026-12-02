package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrUnsupportedFormat = errors.New("unsupported programme format; use .xml, .mpp, .pp, or .xer")
	ErrMPXJNotConfigured = errors.New("MPXJ_PARSER_URL is required to import binary .pp, .mpp, or .xer files")
)

type CompositeParser struct {
	mpxjURL    string
	httpClient *http.Client
}

func NewCompositeParser(mpxjURL string) *CompositeParser {
	return &CompositeParser{
		mpxjURL:    strings.TrimRight(strings.TrimSpace(mpxjURL), "/"),
		httpClient: &http.Client{Timeout: 90 * time.Second},
	}
}

func (p *CompositeParser) Parse(ctx context.Context, filename string, data []byte) (*ParsedProgramme, error) {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	switch ext {
	case ".xml":
		return ParseMSProjectXML(data)
	case ".pp", ".mpp", ".xer":
		return p.parseViaMPXJ(ctx, filename, data)
	default:
		return nil, ErrUnsupportedFormat
	}
}

func (p *CompositeParser) parseViaMPXJ(ctx context.Context, filename string, data []byte) (*ParsedProgramme, error) {
	if p.mpxjURL == "" {
		return nil, ErrMPXJNotConfigured
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.mpxjURL+"/parse", &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call mpxj parser: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 25*1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("mpxj parser error (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var out ParsedProgramme
	if err := json.Unmarshal(respBytes, &out); err != nil {
		return nil, fmt.Errorf("decode mpxj output: %w", err)
	}
	return &out, nil
}
