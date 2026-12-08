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

type memoryEnquiryStore struct { items []storage.Enquiry; nextID int64; notes []storage.EnquiryNote; nextNoteID int64; reminders []storage.EnquiryReminder; nextReminderID int64; clients []storage.Client }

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

func (m *memoryEnquiryStore) AddEnquiryNote(_ context.Context, enquiryID int64, note string) (storage.EnquiryNote, error) {
	for _, item := range m.items {
		if item.ID == enquiryID {
			m.nextNoteID++
			created := storage.EnquiryNote{ID:m.nextNoteID,EnquiryID:enquiryID,Note:note,CreatedAt:time.Now()}
			m.notes = append(m.notes,created)
			return created,nil
		}
	}
	return storage.EnquiryNote{}, context.Canceled
}
func (m *memoryEnquiryStore) ListEnquiryNotes(_ context.Context, enquiryID int64) ([]storage.EnquiryNote, error) {
	found := false
	for _, item := range m.items { if item.ID == enquiryID { found = true; break } }
	if !found { return nil,context.Canceled }
	out := make([]storage.EnquiryNote,0)
	for _, item := range m.notes { if item.EnquiryID == enquiryID { out = append(out,item) } }
	return out,nil
}


func (m *memoryEnquiryStore) AddEnquiryReminder(_ context.Context, enquiryID int64, title string, dueAt time.Time) (storage.EnquiryReminder,error) {
	for _, item := range m.items { if item.ID == enquiryID { m.nextReminderID++; reminder := storage.EnquiryReminder{ID:m.nextReminderID,EnquiryID:enquiryID,Title:title,DueAt:dueAt,CreatedAt:time.Now()}; m.reminders=append(m.reminders,reminder); return reminder,nil } }
	return storage.EnquiryReminder{},context.Canceled
}
func (m *memoryEnquiryStore) ListEnquiryReminders(_ context.Context, enquiryID int64) ([]storage.EnquiryReminder,error) {
	found:=false; for _, item := range m.items { if item.ID==enquiryID { found=true; break } }; if !found { return nil,context.Canceled }
	out:=[]storage.EnquiryReminder{}; for _, item:=range m.reminders { if item.EnquiryID==enquiryID { out=append(out,item) } }; return out,nil
}
func (m *memoryEnquiryStore) SetEnquiryReminderCompleted(_ context.Context, enquiryID, reminderID int64, completed bool) error {
	for i:=range m.reminders { if m.reminders[i].ID==reminderID && m.reminders[i].EnquiryID==enquiryID { m.reminders[i].Completed=completed; return nil } }; return context.Canceled
}

func (m *memoryEnquiryStore) ConvertEnquiryToClient(_ context.Context, enquiryID int64) (storage.Client,error) {
	for _, enquiry := range m.items {
		if enquiry.ID == enquiryID {
			for _, client := range m.clients { if client.Email == strings.ToLower(enquiry.Email) { return client,nil } }
			client := storage.Client{ID:int64(len(m.clients)+1),Name:enquiry.Name,Email:strings.ToLower(enquiry.Email),Company:enquiry.Company,CreatedAt:time.Now(),EnquiryCount:1}
			m.clients=append(m.clients,client)
			return client,nil
		}
	}
	return storage.Client{},context.Canceled
}
func (m *memoryEnquiryStore) ListClients(_ context.Context) ([]storage.Client,error) { return m.clients,nil }

func (m *memoryEnquiryStore) GetAdminOverview(_ context.Context) (storage.AdminOverview, error) {
	overview := storage.AdminOverview{TotalEnquiries:len(m.items),TotalClients:len(m.clients),RecentEnquiries:[]storage.Enquiry{},UpcomingReminders:[]storage.UpcomingReminder{}}
	for _, item := range m.items {
		switch item.Status { case "new": overview.NewEnquiries++; case "in_progress": overview.InProgressEnquiries++; case "closed": overview.ClosedEnquiries++ }
		if len(overview.RecentEnquiries) < 5 { overview.RecentEnquiries=append(overview.RecentEnquiries,item) }
	}
	for _, reminder := range m.reminders {
		if reminder.Completed { continue }
		for _, enquiry := range m.items {
			if enquiry.ID == reminder.EnquiryID {
				overview.UpcomingReminders=append(overview.UpcomingReminders,storage.UpcomingReminder{ID:reminder.ID,EnquiryID:reminder.EnquiryID,Title:reminder.Title,DueAt:reminder.DueAt,EnquirySubject:enquiry.Subject,ClientName:enquiry.Name})
				break
			}
		}
	}
	return overview,nil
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

func TestAdminCanAddAndListEnquiryNotes(t *testing.T) {
	store := &memoryEnquiryStore{items: []storage.Enquiry{{ID:1,Name:"Test Client",Email:"client@example.com",Subject:"Website",Message:"A website enquiry",Status:"new"}}}
	handler := NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	request := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method,path,strings.NewReader(body))
		req.Header.Set("Authorization","Bearer secret-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec,req)
		return rec
	}
	created := request(http.MethodPost,"/api/v1/admin/enquiries/1/notes",`{"note":"Called the client and agreed to send a proposal."}`)
	if created.Code != http.StatusCreated { t.Fatalf("expected 201, got %d: %s",created.Code,created.Body.String()) }
	listed := request(http.MethodGet,"/api/v1/admin/enquiries/1/notes","")
	if listed.Code != http.StatusOK { t.Fatalf("expected 200, got %d: %s",listed.Code,listed.Body.String()) }
	if !strings.Contains(listed.Body.String(),"agreed to send a proposal") { t.Fatalf("expected note in response, got %s",listed.Body.String()) }
}

func TestAdminRejectsEmptyEnquiryNote(t *testing.T) {
	store := &memoryEnquiryStore{items: []storage.Enquiry{{ID:1}}}
	handler := NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	req := httptest.NewRequest(http.MethodPost,"/api/v1/admin/enquiries/1/notes",strings.NewReader(`{"note":"  "}`))
	req.Header.Set("Authorization","Bearer secret-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec,req)
	if rec.Code != http.StatusUnprocessableEntity { t.Fatalf("expected 422, got %d",rec.Code) }
}

func TestAdminCanCreateListAndCompleteReminder(t *testing.T) {
	store:=&memoryEnquiryStore{items:[]storage.Enquiry{{ID:1,Name:"Test",Email:"test@example.com",Subject:"Project",Message:"Hello",Status:"new"}}}
	handler:=NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	request:=func(method,path,body string)*httptest.ResponseRecorder { req:=httptest.NewRequest(method,path,strings.NewReader(body)); req.Header.Set("Authorization","Bearer secret-token"); req.Header.Set("Content-Type","application/json"); rec:=httptest.NewRecorder(); handler.ServeHTTP(rec,req); return rec }
	due:=time.Now().Add(24*time.Hour).UTC().Format(time.RFC3339)
	created:=request(http.MethodPost,"/api/v1/admin/enquiries/1/reminders",`{"title":"Send project proposal","dueAt":"`+due+`"}`)
	if created.Code!=http.StatusCreated { t.Fatalf("expected 201, got %d: %s",created.Code,created.Body.String()) }
	listed:=request(http.MethodGet,"/api/v1/admin/enquiries/1/reminders","")
	if listed.Code!=http.StatusOK || !strings.Contains(listed.Body.String(),"Send project proposal") { t.Fatalf("expected reminder in list, got %d: %s",listed.Code,listed.Body.String()) }
	updated:=request(http.MethodPatch,"/api/v1/admin/enquiries/1/reminders/1",`{"completed":true}`)
	if updated.Code!=http.StatusOK || !store.reminders[0].Completed { t.Fatalf("expected completed reminder, got %d",updated.Code) }
}

func TestAdminRejectsInvalidReminder(t *testing.T) {
	store:=&memoryEnquiryStore{items:[]storage.Enquiry{{ID:1}}}
	handler:=NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	req:=httptest.NewRequest(http.MethodPost,"/api/v1/admin/enquiries/1/reminders",strings.NewReader(`{"title":"","dueAt":"tomorrow"}`))
	req.Header.Set("Authorization","Bearer secret-token")
	rec:=httptest.NewRecorder(); handler.ServeHTTP(rec,req)
	if rec.Code!=http.StatusUnprocessableEntity { t.Fatalf("expected 422, got %d: %s",rec.Code,rec.Body.String()) }
}

func TestAdminCanConvertEnquiryAndListClients(t *testing.T) {
	store:=&memoryEnquiryStore{items:[]storage.Enquiry{{ID:7,Name:"Amina Client",Email:"AMINA@example.com",Company:"Amina Ltd",Subject:"Website",Message:"Need a website",Status:"new"}}}
	handler:=NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	request:=func(method,path string)*httptest.ResponseRecorder { req:=httptest.NewRequest(method,path,nil); req.Header.Set("Authorization","Bearer secret-token"); rec:=httptest.NewRecorder(); handler.ServeHTTP(rec,req); return rec }
	converted:=request(http.MethodPost,"/api/v1/admin/enquiries/7/convert")
	if converted.Code!=http.StatusOK || !strings.Contains(converted.Body.String(),"amina@example.com") { t.Fatalf("expected converted client, got %d: %s",converted.Code,converted.Body.String()) }
	listed:=request(http.MethodGet,"/api/v1/admin/clients")
	if listed.Code!=http.StatusOK || !strings.Contains(listed.Body.String(),"Amina Client") { t.Fatalf("expected client in directory, got %d: %s",listed.Code,listed.Body.String()) }
}


func TestAdminAuthenticationLocksOutRepeatedFailures(t *testing.T) {
	store := &memoryEnquiryStore{}
	handler := NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard, nil)), nil, store, "secret-token")
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/enquiries", nil)
		req.RemoteAddr = "192.0.2.44:1234"
		req.Header.Set("Authorization", "Bearer wrong-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized { t.Fatalf("attempt %d: expected 401, got %d", i+1, rec.Code) }
		if rec.Header().Get("Cache-Control") == "" { t.Fatal("admin response must disable caching") }
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/enquiries", nil)
	req.RemoteAddr = "192.0.2.44:1234"
	req.Header.Set("Authorization", "Bearer secret-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests { t.Fatalf("expected lockout 429, got %d", rec.Code) }
	if rec.Header().Get("Retry-After") == "" { t.Fatal("expected Retry-After during lockout") }
}


func TestAdminOverviewReturnsWorkspaceMetrics(t *testing.T) {
	store := &memoryEnquiryStore{
		items: []storage.Enquiry{
			{ID:1,Name:"New Lead",Email:"new@example.com",Subject:"New project",Status:"new"},
			{ID:2,Name:"Active Lead",Email:"active@example.com",Subject:"Active project",Status:"in_progress"},
			{ID:3,Name:"Closed Lead",Email:"closed@example.com",Subject:"Closed project",Status:"closed"},
		},
		clients: []storage.Client{{ID:1,Name:"Existing Client",Email:"client@example.com"}},
	}
	handler := NewHandlerWithLeadManagement(slog.New(slog.NewTextHandler(io.Discard,nil)),nil,store,"secret-token")
	req := httptest.NewRequest(http.MethodGet,"/api/v1/admin/overview",nil)
	req.Header.Set("Authorization","Bearer secret-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec,req)
	if rec.Code != http.StatusOK { t.Fatalf("expected 200, got %d: %s",rec.Code,rec.Body.String()) }
	for _, expected := range []string{`"totalEnquiries":3`,`"newEnquiries":1`,`"inProgressEnquiries":1`,`"closedEnquiries":1`,`"totalClients":1`} {
		if !strings.Contains(rec.Body.String(),expected) { t.Fatalf("expected %s in response: %s",expected,rec.Body.String()) }
	}
}

