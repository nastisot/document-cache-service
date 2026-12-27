//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type apiClient struct {
	baseURL string
	client  *http.Client
}

func (c *apiClient) request(t *testing.T, method, path, contentType string, body io.Reader, wantStatus int) []byte {
	t.Helper()

	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		t.Fatal(err)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: expected status %d, got %d: %s", method, strings.SplitN(path, "?", 2)[0], wantStatus, resp.StatusCode, data)
	}

	return data
}

func (c *apiClient) register(t *testing.T, adminToken, login, password string) {
	t.Helper()

	body, err := json.Marshal(map[string]string{
		"token": adminToken,
		"login": login,
		"pswd":  password,
	})
	if err != nil {
		t.Fatal(err)
	}

	c.request(t, http.MethodPost, "/api/register", "application/json", bytes.NewReader(body), http.StatusOK)
}

func (c *apiClient) login(t *testing.T, login, password string) string {
	t.Helper()

	form := url.Values{
		"login": {login},
		"pswd":  {password},
	}

	data := c.request(t, http.MethodPost, "/api/auth", "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), http.StatusOK)

	var result struct {
		Response struct {
			Token string `json:"token"`
		} `json:"response"`
	}

	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}

	if result.Response.Token == "" {
		t.Fatal("empty authentication token")
	}

	return result.Response.Token
}

func (c *apiClient) upload(t *testing.T, token, name, mimeType string, public bool, grants []string, jsonData, fileData []byte) {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	meta, err := json.Marshal(map[string]any{
		"token":  token,
		"name":   name,
		"mime":   mimeType,
		"file":   fileData != nil,
		"public": public,
		"grant":  grants,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := writer.WriteField("meta", string(meta)); err != nil {
		t.Fatal(err)
	}

	if jsonData != nil {
		if err := writer.WriteField("json", string(jsonData)); err != nil {
			t.Fatal(err)
		}
	}

	if fileData != nil {
		part, err := writer.CreateFormFile("file", name)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := part.Write(fileData); err != nil {
			t.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	c.request(t, http.MethodPost, "/api/docs", writer.FormDataContentType(), &body, http.StatusOK)
}

type documentItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (c *apiClient) list(t *testing.T, token, owner string) []documentItem {
	t.Helper()

	query := url.Values{"token": {token}}

	if owner != "" {
		query.Set("login", owner)
	}

	data := c.request(t, http.MethodGet, "/api/docs?"+query.Encode(), "", nil, http.StatusOK)

	var result struct {
		Data struct {
			Docs []documentItem `json:"docs"`
		} `json:"data"`
	}

	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}

	return result.Data.Docs
}

func documentPath(id, token string) string {
	return "/api/docs/" + id +
		"?token=" + url.QueryEscape(token)
}

func TestDocumentLifecycle(t *testing.T) {
	baseURL := os.Getenv("E2E_BASE_URL")
	adminToken := os.Getenv("E2E_ADMIN_TOKEN")

	if baseURL == "" || adminToken == "" {
		t.Fatal("E2E_BASE_URL and E2E_ADMIN_TOKEN are required")
	}

	c := &apiClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	suffix := time.Now().Format("20060102150405.000000000")
	suffix = strings.ReplaceAll(suffix, ".", "")

	owner := "owner" + suffix
	reader := "reader" + suffix
	outsider := "outsider" + suffix
	password := "Strong123!"

	c.register(t, adminToken, owner, password)
	c.register(t, adminToken, reader, password)
	c.register(t, adminToken, outsider, password)

	ownerToken := c.login(t, owner, password)
	readerToken := c.login(t, reader, password)
	outsiderToken := c.login(t, outsider, password)

	if docs := c.list(t, ownerToken, ""); len(docs) != 0 {
		t.Fatal("expected an empty document list")
	}

	content := []byte("Integration test document")

	c.upload(t, ownerToken, "report.txt", "text/plain", false, []string{reader}, nil, content)

	docs := c.list(t, ownerToken, "")
	if len(docs) != 1 || docs[0].Name != "report.txt" {
		t.Fatalf("unexpected document list: %+v", docs)
	}

	id := docs[0].ID
	if id == "" {
		t.Fatal("empty document ID")
	}

	for range 2 {
		data := c.request(t, http.MethodGet, documentPath(id, ownerToken), "", nil, http.StatusOK)

		if !bytes.Equal(data, content) {
			t.Fatal("unexpected file content")
		}
	}

	data := c.request(t, http.MethodGet, documentPath(id, readerToken), "", nil, http.StatusOK)
	if !bytes.Equal(data, content) {
		t.Fatal("unexpected shared file content")
	}

	c.request(t, http.MethodGet, documentPath(id, outsiderToken), "", nil, http.StatusForbidden)

	if docs := c.list(t, readerToken, owner); len(docs) != 1 {
		t.Fatal("granted user cannot see shared document")
	}

	if docs := c.list(t, outsiderToken, owner); len(docs) != 0 {
		t.Fatal("private document leaked through list")
	}

	data = c.request(t, http.MethodHead, documentPath(id, readerToken), "", nil, http.StatusOK)
	if len(data) != 0 {
		t.Fatal("HEAD returned a response body")
	}

	c.request(t, http.MethodDelete, documentPath(id, readerToken), "", nil, http.StatusForbidden)
	c.request(t, http.MethodDelete, documentPath(id, ownerToken), "", nil, http.StatusOK)
	c.request(t, http.MethodGet, documentPath(id, ownerToken), "", nil, http.StatusBadRequest)

	if docs := c.list(t, ownerToken, ""); len(docs) != 0 {
		t.Fatal("deleted document remains in owner's list")
	}

	if docs := c.list(t, readerToken, owner); len(docs) != 0 {
		t.Fatal("deleted document remains in reader's list")
	}

	c.request(t, http.MethodDelete, "/api/auth/"+url.PathEscape(ownerToken), "", nil, http.StatusOK)
	c.request(t, http.MethodGet, "/api/docs?token="+url.QueryEscape(ownerToken), "", nil, http.StatusUnauthorized)
}

func TestPublicJSONDocument(t *testing.T) {
	baseURL := os.Getenv("E2E_BASE_URL")
	adminToken := os.Getenv("E2E_ADMIN_TOKEN")

	if baseURL == "" || adminToken == "" {
		t.Fatal("E2E_BASE_URL and E2E_ADMIN_TOKEN are required")
	}

	c := &apiClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	suffix := time.Now().Format("20060102150405.000000000")
	suffix = strings.ReplaceAll(suffix, ".", "")

	owner := "owner" + suffix
	reader := "reader" + suffix
	password := "Strong123!"

	c.register(t, adminToken, owner, password)
	c.register(t, adminToken, reader, password)

	ownerToken := c.login(t, owner, password)
	readerToken := c.login(t, reader, password)

	c.upload(t, ownerToken, "public.json", "application/json", true, nil, []byte(`{"amount":15000,"currency":"RUB"}`), nil)
	c.upload(t, ownerToken, "private.json", "application/json", false, nil, []byte(`{"secret":true}`), nil)

	docs := c.list(t, readerToken, owner)

	if len(docs) != 1 || docs[0].Name != "public.json" {
		t.Fatalf("unexpected public document list: %+v", docs)
	}

	id := docs[0].ID

	for range 2 {
		data := c.request(t, http.MethodGet, documentPath(id, readerToken), "", nil, http.StatusOK)

		var result struct {
			Data struct {
				Amount   int    `json:"amount"`
				Currency string `json:"currency"`
			} `json:"data"`
		}

		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}

		if result.Data.Amount != 15000 ||
			result.Data.Currency != "RUB" {
			t.Fatalf("unexpected JSON content: %s", data)
		}
	}

	query := url.Values{
		"token": {ownerToken},
		"key":   {"name"},
		"value": {"private.json"},
		"limit": {"1"},
	}

	data := c.request(t, http.MethodGet, "/api/docs?"+query.Encode(), "", nil, http.StatusOK)

	var filtered struct {
		Data struct {
			Docs []documentItem `json:"docs"`
		} `json:"data"`
	}

	if err := json.Unmarshal(data, &filtered); err != nil {
		t.Fatal(err)
	}

	if len(filtered.Data.Docs) != 1 || filtered.Data.Docs[0].Name != "private.json" {
		t.Fatalf("unexpected filtered list: %s", data)
	}

	data = c.request(t, http.MethodHead, "/api/docs?"+query.Encode(), "", nil, http.StatusOK)

	if len(data) != 0 {
		t.Fatal("HEAD returned a response body")
	}

	for _, doc := range c.list(t, ownerToken, "") {
		c.request(t, http.MethodDelete, documentPath(doc.ID, ownerToken), "", nil, http.StatusOK)
	}

	if docs := c.list(t, readerToken, owner); len(docs) != 0 {
		t.Fatal("deleted public document remains visible")
	}
}
