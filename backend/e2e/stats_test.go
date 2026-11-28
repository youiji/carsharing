package e2e

import (
	"net/http"
	"testing"
)

func TestStats(t *testing.T) {
	e := newEnv(t)
	manager := e.login(t, "manager1@carsharing.local", "Manager123!")
	client := e.login(t, "ivan.petrov@example.com", "Client123!")

	t.Run("клиенту недоступна", func(t *testing.T) {
		r := e.requestAs(t, client, http.MethodGet, "/api/stats", nil)
		if r.status != http.StatusForbidden {
			t.Errorf("статус %d, ожидали 403", r.status)
		}
	})

	r := e.requestAs(t, manager, http.MethodGet, "/api/stats", nil)
	if r.status != http.StatusOK {
		t.Fatalf("статус %d %v", r.status, r.body)
	}

	checkMap := func(t *testing.T, field string, want map[string]float64) {
		t.Helper()
		got, _ := r.body[field].(map[string]any)
		if len(got) != len(want) {
			t.Errorf("%s: ключей %d, ожидали %d: %v", field, len(got), len(want), got)
		}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s[%s] = %v, ожидали %v", field, k, got[k], v)
			}
		}
	}

	t.Run("пользователи", func(t *testing.T) {
		if r.body["users_total"] != float64(9) {
			t.Errorf("users_total = %v", r.body["users_total"])
		}
		checkMap(t, "users_by_role", map[string]float64{"client": 6, "manager": 2, "admin": 1})
	})

	t.Run("машины, включая статусы", func(t *testing.T) {
		checkMap(t, "cars_by_status", map[string]float64{
			"available": 12, "booked": 2, "in_use": 2, "maintenance": 1, "decommissioned": 1,
		})
	})

	t.Run("аренды", func(t *testing.T) {
		checkMap(t, "rentals_by_status", map[string]float64{"booked": 2, "active": 2, "completed": 8, "cancelled": 2})
	})

	t.Run("среднее ожидание", func(t *testing.T) {
		if r.body["avg_wait_minutes"] != 8.8 {
			t.Errorf("avg_wait_minutes = %v, ожидали 8.8", r.body["avg_wait_minutes"])
		}
	})

	t.Run("выручка по тарифам, по убыванию", func(t *testing.T) {
		items, _ := r.body["revenue_by_tariff"].([]any)
		want := []struct {
			tariff  string
			count   float64
			revenue float64
		}{
			{"Бизнес", 3, 3199.9},
			{"Эконом", 4, 1763.9},
			{"Комфорт", 3, 1142.7},
		}
		if len(items) != len(want) {
			t.Fatalf("тарифов %d, ожидали %d: %v", len(items), len(want), items)
		}
		for i, w := range want {
			it := items[i].(map[string]any)
			if it["tariff"] != w.tariff || it["rentals_count"] != w.count || it["revenue"] != w.revenue {
				t.Errorf("позиция %d: %v, ожидали %+v", i, it, w)
			}
		}
	})
}
