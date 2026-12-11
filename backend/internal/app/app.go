package app

import (
	"context"
	"log"
	"net/http"
	"path/filepath"
	"runtime/debug"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"carsharing/internal/handlers"
	"carsharing/internal/middleware"
	"carsharing/internal/repository"
	"carsharing/internal/services"
	"carsharing/internal/util"
	"carsharing/internal/web"
)

func NewHandler(pool *pgxpool.Pool, tokens *util.TokenManager, frontendDir string) (http.Handler, error) {
	site, err := web.New(frontendDir)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", newAPI(pool, tokens))
	mux.Handle("GET /swagger/", http.StripPrefix("/swagger", http.FileServer(http.Dir(filepath.Join(frontendDir, "swagger")))))
	mux.Handle("/", site)
	return middleware.AccessLog(middleware.Recover(web.SecurityHeaders(mux))), nil
}

func newAPI(pool *pgxpool.Pool, tokens *util.TokenManager) http.Handler {
	users := repository.NewUserRepository(pool)
	cars := repository.NewCarRepository(pool)
	return handlers.NewRouter(handlers.Deps{
		DB:          pool,
		Auth:        services.NewAuthService(users, tokens),
		Tokens:      tokens,
		Users:       users,
		Cars:        services.NewCarService(cars),
		Tariffs:     services.NewTariffService(repository.NewTariffRepository(pool)),
		Rentals:     services.NewRentalService(repository.NewRentalRepository(pool)),
		Maintenance: services.NewMaintenanceService(repository.NewMaintenanceRepository(pool)),
		UsersAdmin:  services.NewUserService(users),
		Stats:       services.NewStatsService(repository.NewStatsRepository(pool)),
	})
}

func RunBookingExpiry(ctx context.Context, pool *pgxpool.Pool, every time.Duration) {
	svc := services.NewRentalService(repository.NewRentalRepository(pool))
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	check := func() {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("паника при проверке броней: %v\n%s", v, debug.Stack())
			}
		}()

		if n, err := svc.ExpireBookings(ctx); err != nil && ctx.Err() == nil {
			log.Printf("booking expiry: %v", err)
		} else if n > 0 {
			log.Printf("booking expiry: отменено просроченных бронирований: %d", n)
		}
	}

	for {
		check()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
