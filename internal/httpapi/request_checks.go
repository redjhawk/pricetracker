package httpapi

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// checkRequest applies the checks of state-changing API requests (API_SPECIFICATION.md, Conventions):
// the origin first, then the JSON content type of a non-empty body. It answers the refusal itself.
func checkRequest(w http.ResponseWriter, r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	if !sameOrigin(r) {
		writeError(w, http.StatusForbidden, "ORIGIN_NOT_ALLOWED", "Requests from another site are not allowed.")
		return false
	}
	if requestHasBody(r) && !jsonContentType(r) {
		writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Request body must be JSON (Content-Type: application/json).")
		return false
	}
	return true
}

// sameOrigin reports whether the request has no Origin header or one naming the request's Host.
// The scheme is not compared, since HTTPS ends at the reverse proxy; the port is compared as written.
func sameOrigin(r *http.Request) bool {
	values, present := r.Header["Origin"]
	if !present {
		return true
	}
	if len(values) != 1 {
		return false
	}
	origin := values[0]
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false
	}
	if !strings.EqualFold(origin, u.Scheme+"://"+u.Host) {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

// requestHasBody reports whether the request carries a non-empty body. For a body of unknown
// length it reads one byte and puts it back.
func requestHasBody(r *http.Request) bool {
	if r.ContentLength > 0 {
		return true
	}
	if r.ContentLength == 0 || r.Body == nil || r.Body == http.NoBody {
		return false
	}
	var one [1]byte
	n, err := io.ReadFull(r.Body, one[:])
	if n == 1 {
		r.Body = struct {
			io.Reader
			io.Closer
		}{io.MultiReader(bytes.NewReader(one[:]), r.Body), r.Body}
		return true
	}
	return !errors.Is(err, io.EOF)
}

// jsonContentType reports whether the media type of Content-Type is application/json, ignoring case and parameters.
func jsonContentType(r *http.Request) bool {
	mediaType, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
	return strings.EqualFold(strings.TrimSpace(mediaType), "application/json")
}
