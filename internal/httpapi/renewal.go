package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"pricefollower.local/internal/renewal"
)

// LeBoncoin session renewal routes (issue #419, API_SPECIFICATION.md "LeBoncoin session renewal").
const (
	renewalRoutes         = "/api/v1/settings/leboncoin-session/renewals"
	maxRenewalStartBytes  = 1024
	maxRenewalInputBytes  = 16384
	invalidViewportReason = "Request must be empty or contain a valid viewport (width 320–1280, height 360–1000)."
)

var defaultViewport = renewal.Viewport{Width: 1024, Height: 700}

// isRenewalPath reports whether path is a renewal route.
func isRenewalPath(path string) bool {
	return path == renewalRoutes || strings.HasPrefix(path, renewalRoutes+"/")
}

// handleRenewals routes the renewal endpoints.
func (s *Server) handleRenewals(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, renewalRoutes)
	if rest == "" {
		if !allowMethod(w, r, "POST") {
			return
		}
		s.startRenewal(w, r)
		return
	}
	id, action, _ := strings.Cut(strings.TrimPrefix(rest, "/"), "/")
	if !validRenewalID(id) || strings.Contains(action, "/") {
		renewalNotFound(w)
		return
	}
	switch action {
	case "":
		s.renewalResource(w, r, id)
	case "frame":
		if allowMethod(w, r, "GET") {
			s.renewalFrame(w, r, id)
		}
	case "input":
		if allowMethod(w, r, "POST") {
			s.renewalInput(w, r, id)
		}
	default:
		renewalNotFound(w)
	}
}

func (s *Server) renewalResource(w http.ResponseWriter, r *http.Request, id string) {
	switch r.Method {
	case http.MethodGet:
		status, err := s.service.Renewal(r.Context(), id)
		if err != nil {
			serviceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"renewal": status})
	case http.MethodDelete:
		if err := s.service.CancelRenewal(r.Context(), id); err != nil {
			serviceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "This method is not allowed for the route.")
	}
}

func (s *Server) startRenewal(w http.ResponseWriter, r *http.Request) {
	body, ok := readRenewalBody(w, r, maxRenewalStartBytes)
	if !ok {
		return
	}
	viewport, ok := parseViewport(body)
	if !ok {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", invalidViewportReason)
		return
	}
	status, err := s.service.StartRenewal(r.Context(), viewport)
	if err != nil {
		serviceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"renewal": status})
}

// parseViewport reads the optional viewport of a start body; other fields are ignored.
func parseViewport(body []byte) (renewal.Viewport, bool) {
	if len(bytes.TrimSpace(body)) == 0 {
		return defaultViewport, true
	}
	var request struct {
		Viewport *renewal.Viewport `json:"viewport"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&request); err != nil || decoder.More() {
		return renewal.Viewport{}, false
	}
	if request.Viewport == nil {
		return defaultViewport, true
	}
	viewport := *request.Viewport
	if viewport.Width < 320 || viewport.Width > 1280 || viewport.Height < 360 || viewport.Height > 1000 {
		return renewal.Viewport{}, false
	}
	return viewport, true
}

func (s *Server) renewalFrame(w http.ResponseWriter, r *http.Request, id string) {
	frame, err := s.service.RenewalFrame(r.Context(), id)
	if err != nil {
		serviceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(frame) // the client fetches the next frame anyway
}

func (s *Server) renewalInput(w http.ResponseWriter, r *http.Request, id string) {
	status, err := s.service.Renewal(r.Context(), id)
	if err != nil {
		serviceError(w, err)
		return
	}
	body, ok := readRenewalBody(w, r, maxRenewalInputBytes)
	if !ok {
		return
	}
	events, err := renewal.ParseInput(body, status.Viewport)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "The input events are not valid.")
		return
	}
	if err := s.service.SendRenewalInput(r.Context(), id, events); err != nil {
		serviceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readRenewalBody reads a body of at most limit bytes, answering 413 above it.
func readRenewalBody(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "Request body is too large.")
		} else {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", "Request body must be valid JSON.")
		}
		return nil, false
	}
	return body, true
}

// validRenewalID reports whether id has the form of a renewal id: 32 lowercase hexadecimal characters.
func validRenewalID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, c := range id {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func renewalNotFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "RENEWAL_NOT_FOUND", "The renewal was not found.")
}
