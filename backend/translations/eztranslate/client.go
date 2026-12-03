package eztranslate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxRateLimitRetries = 3
	maxRetryAfter       = 30 * time.Second
	tokenExpiryMargin   = 5 * time.Minute
	pageLimit           = 200
)

// Client is a low-level EZTranslate API client.
type Client struct {
	cfg        Config
	httpClient *http.Client

	mu          sync.Mutex
	token       string
	tokenExpiry time.Time
	scopes      string

	now   func() time.Time
	sleep func(ctx context.Context, d time.Duration) error
}

// NewClient creates a new EZTranslate API client.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg.withDefaults(),
		httpClient: &http.Client{Timeout: 60 * time.Second},
		now:        time.Now,
		sleep:      sleepCtx,
	}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Config returns the effective configuration (with defaults applied).
func (c *Client) Config() Config { return c.cfg }

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
}

// GrantedScopes returns the scopes of the current token (fetching one if needed).
func (c *Client) GrantedScopes(ctx context.Context) (string, error) {
	if _, err := c.getToken(ctx); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.scopes, nil
}

func (c *Client) getToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token != "" && c.now().Before(c.tokenExpiry) {
		return c.token, nil
	}

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {c.cfg.ClientID},
		"client_secret": {c.cfg.ClientSecret},
		"scope":         {c.cfg.Scopes},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("eztranslate: failed to build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("eztranslate: token request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("eztranslate: token request failed with status %d: %s", resp.StatusCode, truncate(body, 500))
	}

	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", fmt.Errorf("eztranslate: failed to decode token response: %w", err)
	}
	if tr.AccessToken == "" {
		return "", errors.New("eztranslate: token response without access_token")
	}

	expiresIn := time.Duration(tr.ExpiresIn) * time.Second
	if expiresIn <= tokenExpiryMargin {
		expiresIn = 2 * tokenExpiryMargin
	}
	c.token = tr.AccessToken
	c.tokenExpiry = c.now().Add(expiresIn - tokenExpiryMargin)
	c.scopes = tr.Scope
	if c.scopes == "" {
		c.scopes = c.cfg.Scopes
	}
	return c.token, nil
}

func (c *Client) invalidateToken(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token == token {
		c.token = ""
	}
}

// request describes one API call. Body is kept as bytes so the call can be retried.
type request struct {
	method      string
	path        string
	query       url.Values
	body        []byte
	contentType string
}

// do executes the request, refreshing the token once on 401 and retrying on 429.
// It returns the response body and headers for a 2xx response, or an *APIError.
func (c *Client) do(ctx context.Context, r request) ([]byte, http.Header, error) {
	refreshed := false
	rateLimited := 0

	for {
		token, err := c.getToken(ctx)
		if err != nil {
			return nil, nil, err
		}

		u := strings.TrimSuffix(c.cfg.BaseURL, "/") + r.path
		if len(r.query) > 0 {
			u += "?" + r.query.Encode()
		}

		var bodyReader io.Reader
		if r.body != nil {
			bodyReader = bytes.NewReader(r.body)
		}
		req, err := http.NewRequestWithContext(ctx, r.method, u, bodyReader)
		if err != nil {
			return nil, nil, fmt.Errorf("eztranslate: failed to build request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		if r.contentType != "" {
			req.Header.Set("Content-Type", r.contentType)
		}

		if c.cfg.Debug {
			slog.Debug("eztranslate request", "method", r.method, "url", u)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, nil, fmt.Errorf("eztranslate: %s %s failed: %w", r.method, r.path, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return nil, nil, fmt.Errorf("eztranslate: failed to read response of %s %s: %w", r.method, r.path, readErr)
		}

		if c.cfg.Debug {
			slog.Debug("eztranslate response", "method", r.method, "url", u, "status", resp.StatusCode, "body", truncate(body, 2000))
		}

		switch {
		case resp.StatusCode >= 200 && resp.StatusCode < 300:
			return body, resp.Header, nil

		case resp.StatusCode == http.StatusUnauthorized && !refreshed:
			refreshed = true
			c.invalidateToken(token)
			continue

		case resp.StatusCode == http.StatusTooManyRequests && rateLimited < maxRateLimitRetries:
			rateLimited++
			if err := c.sleep(ctx, retryAfter(resp.Header)); err != nil {
				return nil, nil, err
			}
			continue
		}

		return nil, resp.Header, parseAPIError(resp.StatusCode, body)
	}
}

func retryAfter(h http.Header) time.Duration {
	d := time.Second
	if v := h.Get("Retry-After"); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
			d = time.Duration(secs) * time.Second
		}
	}
	if d > maxRetryAfter {
		d = maxRetryAfter
	}
	return d
}

func parseAPIError(status int, body []byte) error {
	apiErr := &APIError{}
	if err := json.Unmarshal(body, apiErr); err != nil || apiErr.Code == "" {
		apiErr = &APIError{Detail: truncate(body, 500)}
	}
	apiErr.Status = status
	return apiErr
}

// IsAPIError reports whether err is an *APIError with the given code.
func IsAPIError(err error, code string) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == code
}

func truncate(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n]) + "…"
	}
	return string(b)
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	body, _, err := c.do(ctx, request{method: http.MethodGet, path: path, query: query})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("eztranslate: failed to decode %s: %w", path, err)
	}
	return nil
}

func (c *Client) sendJSON(ctx context.Context, method, path string, in, out any) error {
	payload, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("eztranslate: failed to encode request: %w", err)
	}
	body, _, err := c.do(ctx, request{method: method, path: path, body: payload, contentType: "application/json"})
	if err != nil {
		return err
	}
	if out == nil || len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("eztranslate: failed to decode %s: %w", path, err)
	}
	return nil
}

// listAll follows next_cursor until the last page.
func listAll[T any](ctx context.Context, c *Client, path string, query url.Values) ([]T, error) {
	if query == nil {
		query = url.Values{}
	}
	query.Set("limit", strconv.Itoa(pageLimit))

	var all []T
	for {
		var p page[T]
		if err := c.getJSON(ctx, path, query, &p); err != nil {
			return nil, err
		}
		all = append(all, p.Data...)
		if p.NextCursor == nil || *p.NextCursor == "" {
			return all, nil
		}
		query.Set("cursor", *p.NextCursor)
	}
}

// GetProject returns one project.
func (c *Client) GetProject(ctx context.Context, projectID string) (*Project, error) {
	var p Project
	if err := c.getJSON(ctx, "/projects/"+url.PathEscape(projectID), nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// ListProjects lists the projects the integration has access to, filtered by q.
func (c *Client) ListProjects(ctx context.Context, q string) ([]Project, error) {
	query := url.Values{"status": {"all"}}
	if q != "" {
		query.Set("q", q)
	}
	return listAll[Project](ctx, c, "/projects", query)
}

// FindDocumentByExternalID returns the document with the given external id, or nil.
func (c *Client) FindDocumentByExternalID(ctx context.Context, projectID, externalID string) (*Document, error) {
	docs, err := listAll[Document](ctx, c, "/projects/"+url.PathEscape(projectID)+"/documents", url.Values{"external_id": {externalID}})
	if err != nil {
		return nil, err
	}
	for i := range docs {
		if docs[i].ExternalID != nil && *docs[i].ExternalID == externalID {
			return &docs[i], nil
		}
	}
	return nil, nil
}

// contentTypes covers the formats we upload. They are listed explicitly because the
// runtime image (FROM scratch) has no /etc/mime.types and Go's built-in table lacks .md.
var contentTypes = map[string]string{
	".json": "application/json",
	".md":   "text/markdown; charset=utf-8",
	".txt":  "text/plain; charset=utf-8",
	".html": "text/html; charset=utf-8",
	".xml":  "application/xml",
}

// fileContentType returns the MIME type for a filename's extension, or
// application/octet-stream when it is unknown.
func fileContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if t, ok := contentTypes[ext]; ok {
		return t
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	return "application/octet-stream"
}

// writeFilePart adds a file part whose Content-Type matches the filename's extension.
func writeFilePart(w *multipart.Writer, field, filename string, content []byte) error {
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, escapeQuotes(field), escapeQuotes(filename)))
	h.Set("Content-Type", fileContentType(filename))
	part, err := w.CreatePart(h)
	if err != nil {
		return err
	}
	_, err = part.Write(content)
	return err
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

func escapeQuotes(s string) string { return quoteEscaper.Replace(s) }

// UploadDocumentInput describes one document upload.
type UploadDocumentInput struct {
	Filename     string
	Content      []byte
	ExternalID   string
	Title        string
	TargetLangs  []string // nil = all project target languages
	Pretranslate bool     // machine-translate the new jobs right away
}

// UploadDocument uploads a new document to the project.
func (c *Client) UploadDocument(ctx context.Context, projectID string, in UploadDocumentInput) (*Document, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	if err := writeFilePart(w, "files[]", in.Filename, in.Content); err != nil {
		return nil, fmt.Errorf("eztranslate: failed to build upload: %w", err)
	}
	fields := [][2]string{{"pretranslate", strconv.FormatBool(in.Pretranslate)}}
	if in.ExternalID != "" {
		fields = append(fields, [2]string{"external_ids", in.ExternalID})
	}
	if in.Title != "" {
		fields = append(fields, [2]string{"titles", in.Title})
	}
	for _, l := range in.TargetLangs {
		fields = append(fields, [2]string{"target_langs", l})
	}
	for _, f := range fields {
		if err := w.WriteField(f[0], f[1]); err != nil {
			return nil, fmt.Errorf("eztranslate: failed to build upload: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("eztranslate: failed to build upload: %w", err)
	}

	body, _, err := c.do(ctx, request{
		method:      http.MethodPost,
		path:        "/projects/" + url.PathEscape(projectID) + "/documents",
		body:        buf.Bytes(),
		contentType: w.FormDataContentType(),
	})
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data []Document `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("eztranslate: failed to decode upload response: %w", err)
	}
	if len(resp.Data) == 0 {
		return nil, errors.New("eztranslate: upload response without documents")
	}
	return &resp.Data[0], nil
}

// ReplaceDocumentFile uploads a new version of the document's source file.
// With pretranslate, new and changed segments are machine-translated right away.
func (c *Client) ReplaceDocumentFile(ctx context.Context, documentID, filename string, content []byte, pretranslate bool) (*Document, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := writeFilePart(w, "file", filename, content); err != nil {
		return nil, fmt.Errorf("eztranslate: failed to build upload: %w", err)
	}
	if err := w.WriteField("pretranslate", strconv.FormatBool(pretranslate)); err != nil {
		return nil, fmt.Errorf("eztranslate: failed to build upload: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("eztranslate: failed to build upload: %w", err)
	}

	body, _, err := c.do(ctx, request{
		method:      http.MethodPut,
		path:        "/documents/" + url.PathEscape(documentID) + "/file",
		body:        buf.Bytes(),
		contentType: w.FormDataContentType(),
	})
	if err != nil {
		return nil, err
	}
	var doc Document
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("eztranslate: failed to decode replace response: %w", err)
	}
	return &doc, nil
}

// UpdateDocumentTitle renames a document.
func (c *Client) UpdateDocumentTitle(ctx context.Context, documentID, title string) (*Document, error) {
	var doc Document
	if err := c.sendJSON(ctx, http.MethodPatch, "/documents/"+url.PathEscape(documentID), map[string]string{"title": title}, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

// DownloadedTranslation is a translated file plus the state of its job at download time.
type DownloadedTranslation struct {
	Content []byte
	// JobStatus is the X-Job-Status header: new, in_progress, completed or cancelled.
	JobStatus string
	// DocumentVersion is the X-Document-Version header.
	DocumentVersion string
}

// DownloadTranslation downloads the translated file of a document.
func (c *Client) DownloadTranslation(ctx context.Context, documentID, lang string) (*DownloadedTranslation, error) {
	body, header, err := c.do(ctx, request{
		method: http.MethodGet,
		path:   "/documents/" + url.PathEscape(documentID) + "/translations/" + url.PathEscape(lang),
	})
	if err != nil {
		return nil, err
	}
	return &DownloadedTranslation{
		Content:         body,
		JobStatus:       header.Get("X-Job-Status"),
		DocumentVersion: header.Get("X-Document-Version"),
	}, nil
}

// ListWebhooks lists all webhooks of the integration.
func (c *Client) ListWebhooks(ctx context.Context) ([]Webhook, error) {
	return listAll[Webhook](ctx, c, "/webhooks", nil)
}

// CreateWebhook registers a webhook. The returned SigningSecret is only shown once.
func (c *Client) CreateWebhook(ctx context.Context, in WebhookInput) (*Webhook, error) {
	var wh Webhook
	if err := c.sendJSON(ctx, http.MethodPost, "/webhooks", in, &wh); err != nil {
		return nil, err
	}
	return &wh, nil
}

// UpdateWebhook replaces a webhook's settings (e.g. to re-activate a disabled one).
func (c *Client) UpdateWebhook(ctx context.Context, webhookID string, in WebhookInput) (*Webhook, error) {
	var wh Webhook
	if err := c.sendJSON(ctx, http.MethodPut, "/webhooks/"+url.PathEscape(webhookID), in, &wh); err != nil {
		return nil, err
	}
	return &wh, nil
}

// RotateWebhookSecret issues a new signing secret; the old one keeps working for 24 hours.
func (c *Client) RotateWebhookSecret(ctx context.Context, webhookID string) (*Webhook, error) {
	var wh Webhook
	if err := c.sendJSON(ctx, http.MethodPost, "/webhooks/"+url.PathEscape(webhookID)+"/rotate-secret", struct{}{}, &wh); err != nil {
		return nil, err
	}
	return &wh, nil
}

// TestWebhook sends a webhook.test event to the webhook.
func (c *Client) TestWebhook(ctx context.Context, webhookID string) (*WebhookDelivery, error) {
	var d WebhookDelivery
	if err := c.sendJSON(ctx, http.MethodPost, "/webhooks/"+url.PathEscape(webhookID)+"/test", struct{}{}, &d); err != nil {
		return nil, err
	}
	return &d, nil
}
