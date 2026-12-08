package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"carsharing/internal/models"
	"carsharing/internal/repository"
	"carsharing/internal/services"
)

type loginStore struct {
	services.UserStore
	lookups int
}

func (s *loginStore) GetByEmail(context.Context, string) (models.User, error) {
	s.lookups++
	return models.User{}, repository.ErrNotFound
}

func TestLoginLimits(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit int
	}{
		{"email", 5},
		{"ip", 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &loginStore{}
			h := AuthHandler{svc: services.NewAuthService(store, nil)}
			for i := 1; i <= tc.limit+1; i++ {
				email, ip := "client@example.com", "192.0.2.1"
				if tc.name == "email" {
					ip = fmt.Sprintf("192.0.2.%d", i)
				} else {
					email = fmt.Sprintf("client%d@example.com", i)
				}
				body := fmt.Sprintf(`{"email":%q,"password":"incorrect"}`, email)
				req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
				req.RemoteAddr = fmt.Sprintf("%s:%d", ip, 10000+i)
				w := httptest.NewRecorder()
				h.Login(w, req)
				if i <= tc.limit {
					if w.Code != http.StatusUnauthorized || store.lookups != i {
						t.Fatalf("попытка %d: статус %d, обращений %d", i, w.Code, store.lookups)
					}
					continue
				}
				var response struct{ Error struct{ Code string } }
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Fatal(err)
				}
				seconds, err := strconv.Atoi(w.Header().Get("Retry-After"))
				if w.Code != http.StatusTooManyRequests || response.Error.Code != "too_many_attempts" ||
					err != nil || seconds < 1 || seconds > 900 || store.lookups != tc.limit {
					t.Fatalf("статус %d, код %q, Retry-After %q, обращений %d",
						w.Code, response.Error.Code, w.Header().Get("Retry-After"), store.lookups)
				}
			}
		})
	}
}
