// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package http

import (
	"io"
	"mime"
	"net/http"
	"strings"
)

// ResponseBody is the io.ReadCloser returned by request() (and therefore by
// Get/Post). It keeps the historical ReadCloser contract while carrying the
// response metadata a caller may want (status, content type and the final URL
// after redirects) without a second request or a bespoke struct.
//
// The embedded ReadCloser is the response body: closing the ResponseBody
// closes the body, and callers that only want the bytes can keep doing
// io.ReadAll + Close exactly as before.
type ResponseBody struct {
	io.ReadCloser

	statusCode  int
	contentType string
	finalURL    string
}

// newResponseBody wraps a successful (200) response.
func newResponseBody(resp *http.Response) *ResponseBody {
	ct := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if mt, _, err := mime.ParseMediaType(ct); err == nil {
		ct = mt
	}
	ct = strings.ToLower(ct)

	finalURL := ""
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	return &ResponseBody{
		ReadCloser:  resp.Body,
		statusCode:  resp.StatusCode,
		contentType: ct,
		finalURL:    finalURL,
	}
}

// StatusCode returns the HTTP status code of the response.
func (b *ResponseBody) StatusCode() int { return b.statusCode }

// ContentType returns the media type of the response, lowercased and without
// parameters (e.g. "text/html"), or "" when the server sent none.
func (b *ResponseBody) ContentType() string { return b.contentType }

// FinalURL returns the URL that produced the response after following any
// redirects, or "" when it is unknown.
func (b *ResponseBody) FinalURL() string { return b.finalURL }
