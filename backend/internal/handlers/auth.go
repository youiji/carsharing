package handlers

import (
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"carsharing/internal/dto"
	"carsharing/internal/middleware"
	"carsharing/internal/services"
	"carsharing/internal/util"
)

const loginWindow = 15 * time.Minute

type loginAttempts struct {
	count int
	until time.Time
}

type AuthHandler struct {
	svc       *services.AuthService
	mu        sync.Mutex
	attempts  map[string]loginAttempts
	nextClean time.Time
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := util.DecodeJSON(w, r, &req); err != nil {
		util.WriteError(w, r, err)
		return
	}
	user, err := h.svc.Register(r.Context(), req)
	if err != nil {
		util.WriteError(w, r, err)
		return
	}
	util.WriteJSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) retryAfter(email, ip string) time.Duration {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now()

	if !now.Before(h.nextClean) {
		for key, entry := range h.attempts {
			if !entry.until.After(now) {
				delete(h.attempts, key)
			}
		}
		h.nextClean = now.Add(loginWindow)
	}
	var wait time.Duration
	if entry := h.attempts["email:"+email]; entry.count >= 5 {
		wait = max(wait, entry.until.Sub(now))
	}

	if entry := h.attempts["ip:"+ip]; entry.count >= 20 {
		wait = max(wait, entry.until.Sub(now))
	}

	return wait
}

func (h *AuthHandler) recordLogin(email, ip string, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if err == nil {
		delete(h.attempts, "email:"+email)
		return
	}
	if !errors.Is(err, util.ErrInvalidCredentials) {
		return
	}

	if h.attempts == nil {
		h.attempts = make(map[string]loginAttempts)
	}
	now := time.Now()
	for _, key := range []string{"email:" + email, "ip:" + ip} {
		entry := h.attempts[key]
		if !entry.until.After(now) {
			entry = loginAttempts{until: now.Add(loginWindow)}
		}
		entry.count++
		h.attempts[key] = entry
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := util.DecodeJSON(w, r, &req); err != nil {
		util.WriteError(w, r, err)
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	if wait := h.retryAfter(email, ip); wait > 0 {
		seconds := int((wait + time.Second - 1) / time.Second)
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		util.WriteError(w, r, util.ErrTooManyAttempts)
		return
	}

	resp, err := h.svc.Login(r.Context(), req)
	h.recordLogin(email, ip, err)
	if err != nil {
		util.WriteError(w, r, err)
		return
	}
	util.WriteJSON(w, http.StatusOK, resp)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.CurrentUser(r.Context())
	util.WriteJSON(w, http.StatusOK, dto.NewUser(user))
}

func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req dto.ChangePasswordRequest
	if err := util.DecodeJSON(w, r, &req); err != nil {
		util.WriteError(w, r, err)
		return
	}
	user, _ := middleware.CurrentUser(r.Context())
	if err := h.svc.ChangePassword(r.Context(), user.ID, req); err != nil {
		util.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
