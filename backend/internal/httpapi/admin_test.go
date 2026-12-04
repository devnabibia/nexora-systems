package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devnabibia/nexora-systems/backend/internal/storage"
)

type memoryEnquiryStore struct { items []storage.Enquiry; nextID int64 }

func (m *memoryEnquiryStore) CreateEnquiry(_ context.Context,e storage.Enquiry)(int64,error) {
	m.nextID++
	e.ID=m.nextID
	e.Status="new"
	e.CreatedAt=time.Now()
	m.items=append(m.items,e)
	return e.ID,nil
}
func (m *memoryEnquiryStore) ListEnquiries(_ context.Context,status string,limit int)([]storage.Enquiry,error) {
	out:=[]storage.Enquiry{}
	for _,e:=range m.items { if status=="" || e.Status==status { out=append(out,e) } }
	return out,nil
}
func (m *memoryEnquiryStore) UpdateEnquiryStatus(_ context.Context,id int64,status string)error {
	for i:=range m.items { if m.items[i].ID==id { m.items[i].Status=status; return nil } }
	return context.Canceled
}

func TestAdminEnquiriesRequiresBearerToken(t *testing.T) {
	store:=&memoryEnquiryStore{}
	handler:=NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	req:=httptest.NewRequest(http.MethodGet,"/api/v1/admin/enquiries",nil)
	rec:=httptest.NewRecorder()
	handler.ServeHTTP(rec,req)
	if rec.Code!=http.StatusUnauthorized { t.Fatalf("expected 401, got %d",rec.Code) }
}

func TestAdminCanListAndUpdateEnquiries(t *testing.T) {
	store:=&memoryEnquiryStore{items:[]storage.Enquiry{{ID:1,Name:"Test Client",Email:"client@example.com",Subject:"New website",Message:"I need a business website for my company.",Status:"new"}}}
	handler:=NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	req:=httptest.NewRequest(http.MethodGet,"/api/v1/admin/enquiries",nil)
	req.Header.Set("Authorization","Bearer secret-token")
	rec:=httptest.NewRecorder()
	handler.ServeHTTP(rec,req)
	if rec.Code!=http.StatusOK { t.Fatalf("expected 200, got %d: %s",rec.Code,rec.Body.String()) }

	req=httptest.NewRequest(http.MethodPatch,"/api/v1/admin/enquiries/1",strings.NewReader(`{"status":"in_progress"}`))
	req.Header.Set("Authorization","Bearer secret-token")
	req.Header.Set("Content-Type","application/json")
	rec=httptest.NewRecorder()
	handler.ServeHTTP(rec,req)
	if rec.Code!=http.StatusOK { t.Fatalf("expected 200, got %d: %s",rec.Code,rec.Body.String()) }
	if store.items[0].Status!="in_progress" { t.Fatalf("expected updated status, got %q",store.items[0].Status) }
}
