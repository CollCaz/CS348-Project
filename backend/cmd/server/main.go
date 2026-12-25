package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/CollCaz/CS348-Project/internal/ambulances"
	"github.com/CollCaz/CS348-Project/internal/audit"
	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/config"
	"github.com/CollCaz/CS348-Project/internal/dashboard"
	"github.com/CollCaz/CS348-Project/internal/database"
	"github.com/CollCaz/CS348-Project/internal/dispatch"
	"github.com/CollCaz/CS348-Project/internal/donations"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/CollCaz/CS348-Project/internal/middleware"
	"github.com/CollCaz/CS348-Project/internal/notifications"
	"github.com/CollCaz/CS348-Project/internal/reports"
	"github.com/CollCaz/CS348-Project/internal/routing"
	"github.com/CollCaz/CS348-Project/internal/users"
	"github.com/jmoiron/sqlx"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel})))
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := database.Migrate(ctx, db); err != nil {
		return fmt.Errorf("apply database migrations: %w", err)
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           routes(cfg, db),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
	}

	stopped := make(chan error, 1)
	go func() {
		stopped <- server.ListenAndServe()
	}()

	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			server.Close()
			return err
		}
		return nil
	}
}

func health(ping func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "service_unavailable", "Service not ready", nil)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func routes(cfg config.Config, db *sqlx.DB) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /api/health", health(db.PingContext))
	staff := auth.Handler{
		DB: db, CookieSecure: cfg.CookieSecure, SessionTTL: cfg.SessionTTL,
		ResponderLookup: func(ctx context.Context, q sqlx.ExtContext, userID int64) (auth.StaffResponder, error) {
			responder, err := users.ResponderForUser(ctx, q, userID)
			if err != nil {
				return auth.StaffResponder{}, err
			}
			profile := auth.StaffResponder{ID: responder.ID, DutyStatus: responder.DutyStatus}
			if responder.Ambulance != nil {
				profile.Ambulance = &auth.StaffAmbulanceRef{
					ID: responder.Ambulance.ID, UnitNumber: responder.Ambulance.UnitNumber,
				}
			}
			return profile, nil
		},
	}
	userHandlers := users.Handler{DB: db}
	ambulanceHandlers := ambulances.Handler{DB: db}
	reportHandlers := reports.Handler{DB: db}
	dispatchHandlers := dispatch.Handler{DB: db, Provider: routing.NewOSRM(cfg.OSRMBaseURL, cfg.OSRMTimeout)}
	mux.HandleFunc("POST /api/reports", reportHandlers.Submit)
	mux.HandleFunc("GET /api/tracking/{reference}", reportHandlers.Track)
	mux.Handle("GET /api/reports", middleware.RequireSession(db, http.HandlerFunc(reportHandlers.List), "admin", "officer"))
	mux.Handle("GET /api/reports/{id}", middleware.RequireSession(db, http.HandlerFunc(reportHandlers.Get), "admin", "officer", "paramedic"))
	mux.Handle("PATCH /api/reports/{id}", middleware.RequireSession(db, http.HandlerFunc(reportHandlers.Update), "admin"))
	mux.Handle("POST /api/reports/{id}/review", middleware.RequireSession(db, http.HandlerFunc(reportHandlers.Review), "admin", "officer"))
	mux.Handle("POST /api/reports/{id}/cancel", middleware.RequireSession(db, http.HandlerFunc(reportHandlers.Cancel), "admin", "officer"))
	mux.Handle("POST /api/reports/{id}/assignments", middleware.RequireSession(db, http.HandlerFunc(dispatchHandlers.Assign), "admin", "officer"))
	mux.Handle("GET /api/reports/{id}/candidates", middleware.RequireSession(db, http.HandlerFunc(dispatchHandlers.Candidates), "admin", "officer"))
	mux.Handle("GET /api/assignments", middleware.RequireSession(db, http.HandlerFunc(dispatchHandlers.List)))
	mux.Handle("POST /api/assignments/{id}/cancel", middleware.RequireSession(db, http.HandlerFunc(dispatchHandlers.Cancel), "admin", "officer"))
	mux.Handle("POST /api/assignments/{id}/progress", middleware.RequireSession(db, http.HandlerFunc(dispatchHandlers.Progress), "paramedic"))
	mux.Handle("GET /api/assignments/{id}/route", middleware.RequireSession(db, http.HandlerFunc(dispatchHandlers.Route)))
	notificationHandlers := notifications.Handler{DB: db}
	mux.Handle("GET /api/notifications", middleware.RequireSession(db, http.HandlerFunc(notificationHandlers.List)))
	mux.Handle("PATCH /api/notifications/{id}/read", middleware.RequireSession(db, http.HandlerFunc(notificationHandlers.MarkRead)))
	mux.Handle("POST /api/auth/login", http.HandlerFunc(staff.Login))
	mux.Handle("GET /api/auth/me", middleware.RequireSession(db, http.HandlerFunc(staff.Me)))
	mux.Handle("POST /api/auth/logout", middleware.RequireSession(db, http.HandlerFunc(staff.Logout)))
	mux.Handle("POST /api/auth/change-password", middleware.RequireSession(db, http.HandlerFunc(staff.ChangePassword)))
	mux.Handle("GET /api/admin/audit-logs", middleware.RequireSession(db, audit.List(db), "admin"))
	mux.Handle("GET /api/users", middleware.RequireSession(db, http.HandlerFunc(userHandlers.List), "admin"))
	mux.Handle("POST /api/users", middleware.RequireSession(db, http.HandlerFunc(userHandlers.Create), "admin"))
	mux.Handle("PATCH /api/users/{id}", middleware.RequireSession(db, http.HandlerFunc(userHandlers.Update), "admin"))
	mux.Handle("POST /api/users/{id}/reset-password", middleware.RequireSession(db, http.HandlerFunc(userHandlers.ResetPassword), "admin"))
	mux.Handle("GET /api/ambulances", middleware.RequireSession(db, http.HandlerFunc(ambulanceHandlers.List), "admin", "officer"))
	mux.Handle("POST /api/ambulances", middleware.RequireSession(db, http.HandlerFunc(ambulanceHandlers.Create), "admin"))
	mux.Handle("PATCH /api/ambulances/{id}", middleware.RequireSession(db, http.HandlerFunc(ambulanceHandlers.Update), "admin"))
	mux.Handle("PUT /api/ambulances/{id}/location", middleware.RequireSession(db, http.HandlerFunc(ambulanceHandlers.UpdateLocation), "admin", "paramedic"))
	mux.Handle("PUT /api/responders/me/duty", middleware.RequireSession(db, http.HandlerFunc(userHandlers.SetDuty), "paramedic"))
	donationHandlers := donations.Handler{DB: db}
	mux.HandleFunc("GET /api/donations", donationHandlers.List)
	mux.Handle("GET /api/admin/donations", middleware.RequireSession(db, http.HandlerFunc(donationHandlers.ListAdmin), "admin"))
	mux.Handle("POST /api/donations", middleware.RequireSession(db, http.HandlerFunc(donationHandlers.Create), "admin"))
	mux.Handle("PATCH /api/donations/{id}", middleware.RequireSession(db, http.HandlerFunc(donationHandlers.Update), "admin"))
	dashboardHandlers := dashboard.Handler{DB: db}
	mux.Handle("GET /api/admin/dashboard", middleware.RequireSession(db, http.HandlerFunc(dashboardHandlers.Get), "admin"))
	mux.Handle("/", spa("/web"))

	handler := middleware.RateLimit(mux)
	handler = middleware.RequireOrigin(cfg.AppOrigin, handler)
	handler = middleware.Recover(handler)
	return middleware.LogRequests(slog.Default(), handler)
}

func spa(root string) http.Handler {
	files := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		file := filepath.Join(root, filepath.FromSlash(name))
		if info, err := os.Stat(file); err == nil && !info.IsDir() {
			files.ServeHTTP(w, r)
			return
		}
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}

		fallback := r.Clone(r.Context())
		fallback.URL.Path = "/"
		fallback.URL.RawPath = ""
		files.ServeHTTP(w, fallback)
	})
}
