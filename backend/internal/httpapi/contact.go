package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"strconv"
	"time"

	"github.com/devnabibia/nexora-systems/backend/internal/storage"
)

type contactRequest struct {
	Name string `json:"name"`
	Email string `json:"email"`
	Company string `json:"company"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (h *Handler) contact(w http.ResponseWriter,r *http.Request) {
	clientIP := clientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
	if limiter, ok := h.store.(interface {
		AllowContact(context.Context, string, int, time.Duration) (int, bool, error)
	}); ok {
		limitCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		retryAfter, allowed, err := limiter.AllowContact(limitCtx, clientIP, 5, 15*time.Minute)
		cancel()
		if err != nil {
			h.logger.Error("contact rate limit check failed", "error", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"The enquiry service is temporarily unavailable. Please try again shortly."})
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"Too many enquiries. Please wait before trying again."})
			return
		}
	} else if retryAfter, allowed := h.contactLimiter.allow(r.RemoteAddr, r.Header.Get("X-Forwarded-For"), time.Now()); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error":"Too many enquiries. Please wait before trying again."})
		return
	}
	if r.Header.Get("Content-Type")!="" && !strings.HasPrefix(r.Header.Get("Content-Type"),"application/json") {
		writeJSON(w,http.StatusUnsupportedMediaType,map[string]string{"error":"Content-Type must be application/json"}); return
	}
	r.Body=http.MaxBytesReader(w,r.Body,16*1024)
	decoder:=json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input contactRequest
	if err:=decoder.Decode(&input); err!=nil { writeJSON(w,http.StatusBadRequest,map[string]string{"error":"Please submit a valid enquiry."}); return }
	if err:=decoder.Decode(&struct{}{}); !errors.Is(err,io.EOF) { writeJSON(w,http.StatusBadRequest,map[string]string{"error":"Submit one enquiry at a time."}); return }
	input.Name=strings.TrimSpace(input.Name)
	input.Email=strings.TrimSpace(input.Email)
	input.Company=strings.TrimSpace(input.Company)
	input.Subject=strings.TrimSpace(input.Subject)
	input.Message=strings.TrimSpace(input.Message)
	if len(input.Name)<2 || len(input.Name)>100 || len(input.Email)>254 || len(input.Subject)<3 ||
		len(input.Subject)>120 || len(input.Message)<20 || len(input.Message)>5000 ||
		!validEmail(input.Email) || len(input.Company)>120 {
		writeJSON(w,http.StatusUnprocessableEntity,map[string]string{"error":"Check your name, email, subject and message. Messages must be 20–5000 characters."}); return
	}

	ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second)
	defer cancel()
	saved:=false
	if h.store!=nil {
		_,err:=h.store.CreateEnquiry(ctx,storage.Enquiry{Name:input.Name,Email:input.Email,Company:input.Company,Subject:input.Subject,Message:input.Message})
		if err!=nil {
			h.logger.Error("persist contact enquiry failed","error",err)
			writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"We could not safely save your enquiry. Please try again or email us directly."}); return
		}
		saved=true
	}
	apiKey:=strings.TrimSpace(os.Getenv("RESEND_API_KEY"))
	from:=strings.TrimSpace(os.Getenv("RESEND_FROM"))
	to:=strings.TrimSpace(os.Getenv("CONTACT_TO"))
	if apiKey=="" || from=="" || to=="" {
		if saved { writeJSON(w,http.StatusAccepted,map[string]string{"message":"Thank you. Your enquiry has been received and saved. Our team will follow up."}); return }
		h.logger.Error("contact delivery is not configured")
		writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"The enquiry service is temporarily unavailable. Please email nangendodennis@gmail.com directly."}); return
	}
	body:=fmt.Sprintf("New Nabibia Systems enquiry\n\nName: %s\nEmail: %s\nCompany: %s\nSubject: %s\n\n%s",input.Name,input.Email,input.Company,input.Subject,input.Message)
	payload,_:=json.Marshal(map[string]any{"from":from,"to":[]string{to},"reply_to":input.Email,"subject":"Nabibia enquiry: "+input.Subject,"text":body})
	req,err:=http.NewRequestWithContext(ctx,http.MethodPost,"https://api.resend.com/emails",bytes.NewReader(payload))
	if err!=nil {
		if saved { writeJSON(w,http.StatusAccepted,map[string]string{"message":"Your enquiry has been saved. Email notification could not be prepared."}); return }
		writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"Unable to prepare your enquiry."}); return
	}
	req.Header.Set("Authorization","Bearer "+apiKey)
	req.Header.Set("Content-Type","application/json")
	response,err:=http.DefaultClient.Do(req)
	if err!=nil {
		h.logger.Error("contact delivery request failed","error",err)
		if saved { writeJSON(w,http.StatusAccepted,map[string]string{"message":"Your enquiry has been saved. Our team will follow up."}); return }
		writeJSON(w,http.StatusBadGateway,map[string]string{"error":"We could not deliver your enquiry. Please try again or email us directly."}); return
	}
	defer response.Body.Close()
	if response.StatusCode<200 || response.StatusCode>=300 {
		h.logger.Error("contact provider rejected enquiry","status",response.StatusCode)
		if saved { writeJSON(w,http.StatusAccepted,map[string]string{"message":"Your enquiry has been saved. Our team will follow up."}); return }
		writeJSON(w,http.StatusBadGateway,map[string]string{"error":"We could not deliver your enquiry. Please try again or email us directly."}); return
	}
	writeJSON(w,http.StatusAccepted,map[string]string{"message":"Thank you. Your enquiry has been sent to Nabibia Systems."})
}

func validEmail(value string) bool {
	address,err:=mail.ParseAddress(value)
	return err==nil && address.Address==value && strings.Contains(value,".")
}
