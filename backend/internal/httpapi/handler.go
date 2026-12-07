package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Handler struct {
	logger         *slog.Logger
	origins        map[string]struct{}
	allowAll       bool
	store          enquiryStore
	adminToken     string
	contactLimiter *rateLimiter
}

type service struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type project struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

func NewHandler(logger *slog.Logger, allowedOrigins []string) http.Handler {
	return NewHandlerWithLeadManagement(logger, allowedOrigins, nil, "")
}

func NewHandlerWithLeadManagement(logger *slog.Logger, allowedOrigins []string, store enquiryStore, adminToken string) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	origins := make(map[string]struct{})
	allowAll := false
	for _, origin := range allowedOrigins {
		origin = strings.TrimSpace(origin)
		if origin == "*" {
			allowAll = true
		}
		if origin != "" && origin != "*" {
			origins[origin] = struct{}{}
		}
	}

	h := &Handler{
		logger: logger, origins: origins, allowAll: allowAll,
		store: store, adminToken: adminToken,
		contactLimiter: newRateLimiter(8, time.Minute),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /api/v1/services", h.services)
	mux.HandleFunc("GET /api/v1/projects", h.projects)
	mux.Handle("POST /api/v1/contact", h.contactLimiter.middleware(http.HandlerFunc(h.contact)))
	mux.HandleFunc("/api/v1/admin/enquiries", h.adminEnquiries)
	mux.HandleFunc("/api/v1/admin/enquiries/", h.adminEnquiries)
	return h.cors(mux)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "nexora-api"})
}

func (h *Handler) services(w http.ResponseWriter, r *http.Request) {
	items := []service{
		{Slug: "custom-software", Name: "Custom Software", Description: "Purpose-built web platforms, APIs and business systems."},
		{Slug: "digital-products", Name: "Digital Products", Description: "Product design and engineering from concept to launch."},
		{Slug: "cloud-infrastructure", Name: "Cloud & Infrastructure", Description: "Reliable deployment, cloud architecture and infrastructure automation."},
		{Slug: "technology-consulting", Name: "Technology Consulting", Description: "Practical technical direction, reviews and engineering support."},
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) projects(w http.ResponseWriter, r *http.Request) {
	items := []project{
		{Slug: "touchin", Name: "TouchIn", Description: "Inventory management for multi-branch operations.", URL: "https://github.com/devnabibia/TouchIn"},
		{Slug: "wschat", Name: "WSChat", Description: "Real-time messaging with voice and video communication.", URL: "https://github.com/devnabibia/wschat"},
		{Slug: "fursa", Name: "Fursa", Description: "A Kenya-focused marketplace connecting people to opportunities.", URL: "https://github.com/devnabibia/Fursa"},
		{Slug: "finance-tracker", Name: "Finance Tracker", Description: "A personal finance application for tracking money and activity.", URL: "https://github.com/devnabibia/finance_tracker"},
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		origin := r.Header.Get("Origin")
		_, allowed := h.origins[origin]
		if h.allowAll && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
