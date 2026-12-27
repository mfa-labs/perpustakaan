package router_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// doGet issues a GET request with properly encoded query parameters.
func doGet(t *testing.T, handler http.Handler, path string, params map[string]string, token string) *httptest.ResponseRecorder {
	t.Helper()
	return doGetHost(t, handler, "", path, params, token)
}

// doGetHost issues a GET request with an explicit Host header.
func doGetHost(t *testing.T, handler http.Handler, host, path string, params map[string]string, token string) *httptest.ResponseRecorder {
	t.Helper()
	query := url.Values{}
	for key, value := range params {
		query.Set(key, value)
	}
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return doJSONHost(t, handler, http.MethodGet, host, path, nil, token)
}

// filePart describes a file to attach to a multipart request.
type filePart struct {
	field    string
	filename string
	data     []byte
}

// doMultipart issues a multipart/form-data request with optional file upload.
func doMultipart(t *testing.T, handler http.Handler, method, path string, fields map[string]string, file *filePart, token string) *httptest.ResponseRecorder {
	t.Helper()
	return doMultipartHost(t, handler, method, "", path, fields, file, token)
}

// doMultipartHost issues a multipart/form-data request with an explicit Host.
func doMultipartHost(t *testing.T, handler http.Handler, method, host, path string, fields map[string]string, file *filePart, token string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("write field: %v", err)
		}
	}
	if file != nil {
		part, err := writer.CreateFormFile(file.field, file.filename)
		if err != nil {
			t.Fatalf("create file part: %v", err)
		}
		if _, err := part.Write(file.data); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	req := httptest.NewRequest(method, path, &body)
	if host != "" {
		req.Host = host
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// pngHeader is a minimal byte sequence DetectContentType recognises as PNG.
var pngHeader = append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, bytes.Repeat([]byte{0}, 64)...)

// doJSON issues a request with an optional JSON body and bearer token.
func doJSON(t *testing.T, handler http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	return doJSONHost(t, handler, method, "", path, body, token)
}

// doJSONHost issues a JSON request with an explicit Host header.
func doJSONHost(t *testing.T, handler http.Handler, method, host, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if host != "" {
		req.Host = host
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// decodeJSON unmarshals a response body into a generic map.
func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return out
}

// login returns a bearer token for the given credentials.
func login(t *testing.T, handler http.Handler, credentials, password string) string {
	t.Helper()
	return loginHost(t, handler, "", credentials, password)
}

// loginHost returns a bearer token for the given credentials and Host header.
func loginHost(t *testing.T, handler http.Handler, host, credentials, password string) string {
	t.Helper()
	rec := doJSONHost(t, handler, http.MethodPost, host, "/api/auth/login", map[string]any{
		"credentials": credentials,
		"password":    password,
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: status %d body %s", rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	token, _ := body["token"].(string)
	if token == "" {
		t.Fatal("login returned no token")
	}
	return token
}

// hasError reports whether a 422 response carries an error for the field.
func hasError(t *testing.T, rec *httptest.ResponseRecorder, field string) bool {
	t.Helper()
	body := decodeJSON(t, rec)
	errors, ok := body["errors"].(map[string]any)
	if !ok {
		return false
	}
	_, present := errors[field]
	return present
}
