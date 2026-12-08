package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"unicode/utf8"
	"strconv"
	"strings"
	"time"

	"github.com/devnabibia/nexora-systems/backend/internal/storage"
)

type enquiryStore interface {
	CreateEnquiry(ctx context.Context, e storage.Enquiry) (int64, error)
	ListEnquiries(ctx context.Context, status string, limit int) ([]storage.Enquiry, error)
	UpdateEnquiryStatus(ctx context.Context, id int64, status string) error
	AddEnquiryNote(ctx context.Context, enquiryID int64, note string) (storage.EnquiryNote, error)
	ListEnquiryNotes(ctx context.Context, enquiryID int64) ([]storage.EnquiryNote, error)
	AddEnquiryReminder(ctx context.Context, enquiryID int64, title string, dueAt time.Time) (storage.EnquiryReminder, error)
	ListEnquiryReminders(ctx context.Context, enquiryID int64) ([]storage.EnquiryReminder, error)
	SetEnquiryReminderCompleted(ctx context.Context, enquiryID, reminderID int64, completed bool) error
	ConvertEnquiryToClient(ctx context.Context, enquiryID int64) (storage.Client, error)
	ListClients(ctx context.Context) ([]storage.Client, error)
	GetAdminOverview(ctx context.Context) (storage.AdminOverview, error)
}

func (h *Handler) adminEnquiries(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Vary", "Authorization")
	if h.adminToken == "" || h.store == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Lead management is not configured."})
		return
	}
	clientIP := clientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
	if retryAfter, blocked := h.adminAuthLimiter.blocked(clientIP, time.Now()); blocked {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many failed admin sign-in attempts. Try again later."})
		return
	}
	provided := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(h.adminToken)) != 1 {
		h.adminAuthLimiter.recordFailure(clientIP, time.Now())
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
		return
	}
	h.adminAuthLimiter.clear(clientIP)

	if r.URL.Path == "/api/v1/admin/overview" {
		if r.Method != http.MethodGet { w.Header().Set("Allow", "GET"); writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error":"Method not allowed"}); return }
		overview, err := h.store.GetAdminOverview(r.Context())
		if err != nil { h.logger.Error("load admin overview failed", "error", err); writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"Unable to load dashboard overview"}); return }
		writeJSON(w, http.StatusOK, map[string]any{"data": overview})
		return
	}
	if r.URL.Path == "/api/v1/admin/clients" {
		if r.Method != http.MethodGet { w.Header().Set("Allow", "GET"); writeJSON(w,http.StatusMethodNotAllowed,map[string]string{"error":"Method not allowed"}); return }
		items, err := h.store.ListClients(r.Context())
		if err != nil { h.logger.Error("list clients failed","error",err); writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"Unable to load clients"}); return }
		writeJSON(w,http.StatusOK,map[string]any{"data":items})
		return
	}

	rawPath := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/admin/enquiries"), "/")
	parts := strings.Split(rawPath, "/")
	if len(parts) == 2 && parts[1] == "convert" && r.Method == http.MethodPost {
		id, err := strconv.ParseInt(parts[0],10,64)
		if err != nil || id < 1 { writeJSON(w,http.StatusBadRequest,map[string]string{"error":"Invalid enquiry ID"}); return }
		client, err := h.store.ConvertEnquiryToClient(r.Context(),id)
		if err != nil { h.logger.Error("convert enquiry to client failed","error",err); writeJSON(w,http.StatusNotFound,map[string]string{"error":"Enquiry not found or could not be converted"}); return }
		writeJSON(w,http.StatusOK,map[string]any{"data":client})
		return
	}
	if len(parts) >= 2 && parts[1] == "reminders" {
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || id < 1 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid enquiry ID"})
			return
		}
		if len(parts) == 2 {
			switch r.Method {
			case http.MethodGet:
				items, err := h.store.ListEnquiryReminders(r.Context(), id)
				if err != nil { h.logger.Error("list reminders failed", "error", err); writeJSON(w,http.StatusNotFound,map[string]string{"error":"Enquiry not found"}); return }
				writeJSON(w,http.StatusOK,map[string]any{"data":items})
			case http.MethodPost:
				var input struct { Title string `json:"title"`; DueAt string `json:"dueAt"` }
				decoder := json.NewDecoder(http.MaxBytesReader(w,r.Body,2048)); decoder.DisallowUnknownFields()
				if err := decoder.Decode(&input); err != nil { writeJSON(w,http.StatusBadRequest,map[string]string{"error":"Submit a valid reminder"}); return }
				input.Title = strings.TrimSpace(input.Title)
				dueAt, parseErr := time.Parse(time.RFC3339,input.DueAt)
				if parseErr != nil || input.Title == "" || len(input.Title) > 160 { writeJSON(w,http.StatusUnprocessableEntity,map[string]string{"error":"Provide a title (1–160 characters) and a valid due date"}); return }
				item, err := h.store.AddEnquiryReminder(r.Context(),id,input.Title,dueAt)
				if err != nil { h.logger.Error("add reminder failed", "error",err); writeJSON(w,http.StatusNotFound,map[string]string{"error":"Enquiry not found"}); return }
				writeJSON(w,http.StatusCreated,map[string]any{"data":item})
			default:
				w.Header().Set("Allow","GET, POST"); writeJSON(w,http.StatusMethodNotAllowed,map[string]string{"error":"Method not allowed"})
			}
			return
		}
		if len(parts) == 3 && r.Method == http.MethodPatch {
			reminderID, parseErr := strconv.ParseInt(parts[2],10,64)
			if parseErr != nil || reminderID < 1 { writeJSON(w,http.StatusBadRequest,map[string]string{"error":"Invalid reminder ID"}); return }
			var input struct { Completed *bool `json:"completed"` }
			decoder := json.NewDecoder(http.MaxBytesReader(w,r.Body,1024)); decoder.DisallowUnknownFields()
			if err := decoder.Decode(&input); err != nil || input.Completed == nil { writeJSON(w,http.StatusBadRequest,map[string]string{"error":"Provide a completed boolean"}); return }
			if err := h.store.SetEnquiryReminderCompleted(r.Context(),id,reminderID,*input.Completed); err != nil { writeJSON(w,http.StatusNotFound,map[string]string{"error":"Reminder not found"}); return }
			writeJSON(w,http.StatusOK,map[string]string{"message":"Reminder updated"})
			return
		}
		writeJSON(w,http.StatusNotFound,map[string]string{"error":"Reminder route not found"})
		return
	}
	if len(parts) == 2 && parts[1] == "notes" {
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || id < 1 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid enquiry ID"})
			return
		}
		switch r.Method {
		case http.MethodGet:
			items, err := h.store.ListEnquiryNotes(r.Context(), id)
			if err != nil {
				h.logger.Error("list enquiry notes failed", "error", err)
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "Enquiry not found"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"data": items})
		case http.MethodPost:
			var input struct { Note string `json:"note"` }
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&input); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Submit a valid note"})
				return
			}
			input.Note = strings.TrimSpace(input.Note)
			if !utf8.ValidString(input.Note) || len(input.Note) == 0 || len(input.Note) > 2000 {
				writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Notes must contain between 1 and 2000 characters"})
				return
			}
			item, err := h.store.AddEnquiryNote(r.Context(), id, input.Note)
			if err != nil {
				h.logger.Error("add enquiry note failed", "error", err)
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "Enquiry not found"})
				return
			}
			writeJSON(w, http.StatusCreated, map[string]any{"data": item})
		default:
			w.Header().Set("Allow", "GET, POST")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		}
		return
	}
	if rawPath != "" && (len(parts) != 1 || r.Method != http.MethodPatch) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Enquiry route not found"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		status := strings.TrimSpace(r.URL.Query().Get("status"))
		if status != "" && status != "new" && status != "in_progress" && status != "closed" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid status filter"})
			return
		}
		items, err := h.store.ListEnquiries(r.Context(), status, 50)
		if err != nil {
			h.logger.Error("list enquiries failed", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Unable to load enquiries"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": items})
	case http.MethodPatch:
		var input struct { Status string `json:"status"` }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&input); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid status update"})
			return
		}
		if input.Status != "new" && input.Status != "in_progress" && input.Status != "closed" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Status must be new, in_progress or closed"})
			return
		}
		rawID := strings.TrimPrefix(r.URL.Path, "/api/v1/admin/enquiries/")
		id, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || id < 1 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid enquiry ID"})
			return
		}
		if err := h.store.UpdateEnquiryStatus(r.Context(), id, input.Status); err != nil {
			h.logger.Error("update enquiry failed", "error", err)
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Enquiry not found"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Enquiry status updated"})
	default:
		w.Header().Set("Allow", "GET, PATCH")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
	}
}
