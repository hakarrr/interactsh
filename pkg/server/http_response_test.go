package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// The b64_body path writes the body, so the status and headers from the query
// must be applied before it. Writing the body first made net/http commit an
// implicit 200 and silently dropped ?status=.
func TestWriteResponseFromDynamicRequestB64PathHonorsStatusAndHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://example.com/b64_body:aGk=?status=201&header=X-A:1", nil)
	w := httptest.NewRecorder()
	writeResponseFromDynamicRequest(w, req)

	resp := w.Result()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, "hi", string(body))
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	require.Equal(t, "1", resp.Header.Get("X-A"))
}

func TestWriteResponseFromDynamicRequestB64PathAndBodyKeepOrder(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://example.com/b64_body:aGk=?status=418&body=+there&b64_body=IQ==", nil)
	w := httptest.NewRecorder()
	writeResponseFromDynamicRequest(w, req)

	body, err := io.ReadAll(w.Result().Body)
	require.NoError(t, err)
	require.Equal(t, "hi there!", string(body))
	require.Equal(t, http.StatusTeapot, w.Result().StatusCode)
}

// The dynamic response reflects a caller-supplied body, so it must not go out
// with a type a browser would render as a document. A caller who set the
// header themselves keeps their value.
func TestWriteResponseFromDynamicRequestPinsContentType(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://example.com/?body=<script>alert(1)</script>", nil)
	w := httptest.NewRecorder()
	writeResponseFromDynamicRequest(w, req)
	require.Equal(t, "text/plain; charset=utf-8", w.Result().Header.Get("Content-Type"))

	req = httptest.NewRequest(http.MethodGet, "http://example.com/?body=hi&header=Content-Type:text/html", nil)
	w = httptest.NewRecorder()
	writeResponseFromDynamicRequest(w, req)
	require.Equal(t, "text/html", w.Result().Header.Get("Content-Type"))
}
