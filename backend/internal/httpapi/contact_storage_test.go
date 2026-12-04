package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestContactIsAcceptedWhenPersistedWithoutEmailProvider(t *testing.T) {
	t.Setenv("RESEND_API_KEY","")
	t.Setenv("RESEND_FROM","")
	t.Setenv("CONTACT_TO","")
	store:=&memoryEnquiryStore{}
	handler:=NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	body:=`{"name":"Test Client","email":"client@example.com","subject":"Website project","message":"I would like to discuss a new business website project."}`
	req:=httptest.NewRequest(http.MethodPost,"/api/v1/contact",strings.NewReader(body))
	req.Header.Set("Content-Type","application/json")
	rec:=httptest.NewRecorder()
	handler.ServeHTTP(rec,req)
	if rec.Code!=http.StatusAccepted { t.Fatalf("expected 202, got %d: %s",rec.Code,rec.Body.String()) }
	if len(store.items)!=1 { t.Fatalf("expected enquiry to be stored, got %d",len(store.items)) }
}
