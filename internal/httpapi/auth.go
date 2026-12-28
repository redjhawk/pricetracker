package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"pricefollower.local/internal/service"
	"pricefollower.local/internal/store"
	"pricefollower.local/internal/version"
)

const sessionCookie = "pricefollower_session"

type userJSON struct {
	Username           string `json:"username"`
	Role               string `json:"role"`
	MustChangePassword bool   `json:"mustChangePassword"`
}

type adminUserJSON struct {
	Username           string     `json:"username"`
	LastLoginAt        *time.Time `json:"lastLoginAt"`
	MustChangePassword bool       `json:"mustChangePassword"`
}

func newUserJSON(user store.User) userJSON {
	return userJSON{Username: user.Username, Role: user.Role, MustChangePassword: user.TemporaryPassword}
}

func newAdminUserJSON(user store.User) adminUserJSON {
	return adminUserJSON{Username: user.Username, LastLoginAt: user.LastLoginAt, MustChangePassword: user.TemporaryPassword}
}

// handleAPI applies the access rules before routing, after the request checks of API_SPECIFICATION.md:
// auth endpoints are always open, admin endpoints need the admin, and other endpoints need a regular
// user in protected mode.
func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !checkRequest(w, r) {
		return
	}
	path := r.URL.Path
	if strings.HasPrefix(path, "/api/v1/auth/") {
		s.handleAuth(w, r)
		return
	}
	user, loggedIn, err := s.service.SessionUser(r.Context(), sessionToken(r))
	if err != nil {
		serverError(w, err)
		return
	}
	if loggedIn && user.TemporaryPassword {
		// Issue #277: an account with a temporary password may only use /api/v1/auth/*.
		writeError(w, http.StatusForbidden, "PASSWORD_CHANGE_REQUIRED", "Choose your own password to continue.")
		return
	}
	isAdmin := loggedIn && user.Role == "admin"
	if strings.HasPrefix(path, "/api/v1/admin/") {
		switch {
		case !loggedIn:
			writeError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "Log in to continue.")
		case !isAdmin:
			writeError(w, http.StatusForbidden, "FORBIDDEN", "You do not have access to this page.")
		default:
			s.handleAdmin(w, r)
		}
		return
	}
	if isAdmin {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "You do not have access to this page.")
		return
	}
	if loggedIn {
		r = r.WithContext(service.WithPrincipal(r.Context(), service.Principal{UserID: user.ID, Role: user.Role}))
	} else {
		protected, err := s.service.ProtectedMode(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		if protected {
			writeError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "Log in to continue.")
			return
		}
	}
	s.handleData(w, r)
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secureRequest(r)})
}

func (s *Server) handleAuth(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/v1/auth/session":
		if !allowMethod(w, r, http.MethodGet) {
			return
		}
		protected, err := s.service.ProtectedMode(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		mode := "open"
		if protected {
			mode = "protected"
		}
		var current *userJSON
		user, loggedIn, err := s.service.SessionUser(r.Context(), sessionToken(r))
		if err != nil {
			serverError(w, err)
			return
		}
		if loggedIn {
			value := newUserJSON(user)
			current = &value
		}
		writeJSON(w, http.StatusOK, map[string]any{"mode": mode, "user": current, "version": version.Current()})
	case "/api/v1/auth/login":
		if !allowMethod(w, r, http.MethodPost) {
			return
		}
		var body struct{ Username, Password string }
		if !decodeCredentials(w, r, &body) {
			return
		}
		token, user, err := s.service.Login(r.Context(), clientAddress(r), body.Username, body.Password)
		if err != nil {
			serviceError(w, err)
			return
		}
		setSessionCookie(w, r, token, int(service.SessionDuration.Seconds()))
		writeJSON(w, http.StatusOK, map[string]any{"user": newUserJSON(user)})
	case "/api/v1/auth/logout":
		if !allowMethod(w, r, http.MethodPost) {
			return
		}
		if err := s.service.Logout(r.Context(), sessionToken(r)); err != nil {
			serverError(w, err)
			return
		}
		setSessionCookie(w, r, "", -1)
		w.WriteHeader(http.StatusNoContent)
	case "/api/v1/auth/logout-all":
		if !allowMethod(w, r, http.MethodPost) {
			return
		}
		if err := s.service.LogoutEverywhere(r.Context(), sessionToken(r)); err != nil {
			serviceError(w, err)
			return
		}
		setSessionCookie(w, r, "", -1)
		w.WriteHeader(http.StatusNoContent)
	case "/api/v1/auth/password":
		s.handleChangePassword(w, r)
	default:
		writeError(w, http.StatusNotFound, "ROUTE_NOT_FOUND", "API route was not found.")
	}
}

const adminUsersRoute = "/api/v1/admin/users"

func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == adminUsersRoute {
		s.handleAdminUsers(w, r)
		return
	}
	rest, ok := strings.CutPrefix(r.URL.Path, adminUsersRoute+"/")
	username, action, _ := strings.Cut(rest, "/")
	if !ok || username == "" || strings.Contains(action, "/") {
		writeError(w, http.StatusNotFound, "ROUTE_NOT_FOUND", "API route was not found.")
		return
	}
	switch action {
	case "":
		if allowMethod(w, r, http.MethodDelete) {
			s.answerAdminAction(w, s.service.RemoveUser(r.Context(), username))
		}
	case "reset-password":
		if !allowMethod(w, r, http.MethodPost) {
			return
		}
		user, password, err := s.service.ResetUserPassword(r.Context(), username)
		if err != nil {
			serviceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"user": newAdminUserJSON(user), "temporaryPassword": password})
	case "end-sessions":
		if allowMethod(w, r, http.MethodPost) {
			s.answerAdminAction(w, s.service.EndUserSessions(r.Context(), username))
		}
	default:
		writeError(w, http.StatusNotFound, "ROUTE_NOT_FOUND", "API route was not found.")
	}
}

// answerAdminAction answers 204 for a successful action without a body.
func (s *Server) answerAdminAction(w http.ResponseWriter, err error) {
	if err != nil {
		serviceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		users, err := s.service.ListUsers(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		list := make([]adminUserJSON, 0, len(users))
		for _, user := range users {
			list = append(list, newAdminUserJSON(user))
		}
		writeJSON(w, http.StatusOK, map[string]any{"users": list})
	case http.MethodPost:
		// A password field, if sent, is ignored: the server generates a temporary one (issue #277).
		var body struct{ Username string }
		if !decodeCredentials(w, r, &body) {
			return
		}
		user, password, err := s.service.AddUser(r.Context(), body.Username)
		if err != nil {
			serviceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"user": newAdminUserJSON(user), "temporaryPassword": password})
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "This method is not allowed for the route.")
	}
}

func allowMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}
	w.Header().Set("Allow", method)
	writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "This method is not allowed for the route.")
	return false
}

// secureRequest reports whether the request reached the application over HTTPS: directly over TLS,
// or through the reverse proxy, whose first X-Forwarded-Proto entry is https (trusted like CF-Connecting-IP).
func secureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Proto"), ",")
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

// clientAddress returns the client address of login limits: the CF-Connecting-IP header when it is
// a bare IP address (the application is only reachable through Cloudflare), else the connection host.
func clientAddress(r *http.Request) string {
	if addr, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))); err == nil {
		return addr.WithZone("").Unmap().String()
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.WithZone("").Unmap().String()
	}
	return host
}

// decodeCredentials reads one small JSON object with string username and password fields.
func decodeCredentials(w http.ResponseWriter, r *http.Request, body any) bool {
	if err := decodeJSONBody(w, r, body, 4096); err != nil {
		writeInvalidJSON(w)
		return false
	}
	return true
}

func writeInvalidJSON(w http.ResponseWriter) {
	writeError(w, http.StatusBadRequest, "INVALID_JSON", "Request body must be valid JSON.")
}

// decodeJSONBody reads exactly one JSON value of at most limit bytes into body.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, body any, limit int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(body)
	if err == nil && !errors.Is(decoder.Decode(&struct{}{}), io.EOF) {
		err = errors.New("more than one JSON value")
	}
	return err
}

// handleChangePassword serves POST /api/v1/auth/password (issue #277). Without a valid login
// session the answer is 401 whatever the body.
func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var body struct {
		CurrentPassword         string `json:"currentPassword"`
		NewPassword             string `json:"newPassword"`
		NewPasswordConfirmation string `json:"newPasswordConfirmation"`
	}
	if err := decodeJSONBody(w, r, &body, 8192); err != nil {
		if _, loggedIn, sessionErr := s.service.SessionUser(r.Context(), sessionToken(r)); sessionErr == nil && !loggedIn {
			writeError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "Log in to continue.")
			return
		}
		writeInvalidJSON(w)
		return
	}
	err := s.service.ChangePassword(r.Context(), clientAddress(r), sessionToken(r), body.CurrentPassword, body.NewPassword, body.NewPasswordConfirmation)
	if err != nil {
		serviceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
