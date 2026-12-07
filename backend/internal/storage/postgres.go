package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type Enquiry struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Company   string    `json:"company,omitempty"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	ClientID *int64 `json:"clientId,omitempty"`
}

type EnquiryNote struct {
	ID int64 `json:"id"`
	EnquiryID int64 `json:"enquiryId"`
	Note string `json:"note"`
	CreatedAt time.Time `json:"createdAt"`
}

type EnquiryReminder struct {
	ID int64 `json:"id"`
	EnquiryID int64 `json:"enquiryId"`
	Title string `json:"title"`
	DueAt time.Time `json:"dueAt"`
	Completed bool `json:"completed"`
	CreatedAt time.Time `json:"createdAt"`
}

type Client struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
	Company string `json:"company,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	EnquiryCount int `json:"enquiryCount"`
}

type Postgres struct { db *sql.DB }

func OpenPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	if strings.TrimSpace(dsn) == "" { return nil, errors.New("database URL is required") }
	db, err := sql.Open("postgres", dsn)
	if err != nil { return nil, fmt.Errorf("open postgres: %w", err) }
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil { db.Close(); return nil, fmt.Errorf("connect postgres: %w", err) }
	const schema = `CREATE TABLE IF NOT EXISTS nexora_enquiries (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(254) NOT NULL,
		company VARCHAR(120) NOT NULL DEFAULT '',
		subject VARCHAR(120) NOT NULL,
		message TEXT NOT NULL,
		status VARCHAR(20) NOT NULL DEFAULT 'new' CHECK (status IN ('new','in_progress','closed')),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS nexora_enquiries_created_at_idx ON nexora_enquiries (created_at DESC);
	CREATE INDEX IF NOT EXISTS nexora_enquiries_status_idx ON nexora_enquiries (status);
	CREATE TABLE IF NOT EXISTS nexora_enquiry_notes (
		id BIGSERIAL PRIMARY KEY,
		enquiry_id BIGINT NOT NULL REFERENCES nexora_enquiries(id) ON DELETE CASCADE,
		note TEXT NOT NULL CHECK (char_length(note) BETWEEN 1 AND 2000),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS nexora_enquiry_notes_enquiry_idx ON nexora_enquiry_notes (enquiry_id, created_at DESC);
	CREATE TABLE IF NOT EXISTS nexora_enquiry_reminders (
		id BIGSERIAL PRIMARY KEY,
		enquiry_id BIGINT NOT NULL REFERENCES nexora_enquiries(id) ON DELETE CASCADE,
		title VARCHAR(160) NOT NULL CHECK (char_length(title) BETWEEN 1 AND 160),
		due_at TIMESTAMPTZ NOT NULL,
		completed BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS nexora_enquiry_reminders_due_idx ON nexora_enquiry_reminders (due_at, completed);
	CREATE TABLE IF NOT EXISTS nexora_clients (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(254) NOT NULL UNIQUE,
		company VARCHAR(120) NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	ALTER TABLE nexora_enquiries ADD COLUMN IF NOT EXISTS client_id BIGINT REFERENCES nexora_clients(id) ON DELETE SET NULL;
	CREATE INDEX IF NOT EXISTS nexora_enquiries_client_idx ON nexora_enquiries (client_id);`
	if _, err := db.ExecContext(ctx, schema); err != nil { db.Close(); return nil, fmt.Errorf("migrate enquiries: %w", err) }
	return &Postgres{db: db}, nil
}

func (p *Postgres) Close() error { return p.db.Close() }

func (p *Postgres) CreateEnquiry(ctx context.Context, e Enquiry) (int64, error) {
	var id int64
	err := p.db.QueryRowContext(ctx, `INSERT INTO nexora_enquiries (name,email,company,subject,message)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`, e.Name,e.Email,e.Company,e.Subject,e.Message).Scan(&id)
	return id, err
}

func (p *Postgres) ListEnquiries(ctx context.Context, status string, limit int) ([]Enquiry, error) {
	if limit < 1 || limit > 100 { limit = 50 }
	query := `SELECT id,name,email,company,subject,message,status,created_at,client_id FROM nexora_enquiries`
	args := []any{}
	if status != "" { query += " WHERE status = $1"; args = append(args,status) }
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d",len(args)+1)
	args = append(args,limit)
	rows, err := p.db.QueryContext(ctx,query,args...)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Enquiry,0)
	for rows.Next() {
		var e Enquiry
		if err := rows.Scan(&e.ID,&e.Name,&e.Email,&e.Company,&e.Subject,&e.Message,&e.Status,&e.CreatedAt,&e.ClientID); err != nil { return nil,err }
		items = append(items,e)
	}
	return items, rows.Err()
}

func (p *Postgres) UpdateEnquiryStatus(ctx context.Context, id int64, status string) error {
	result, err := p.db.ExecContext(ctx,`UPDATE nexora_enquiries SET status=$1 WHERE id=$2`,status,id)
	if err != nil { return err }
	count, err := result.RowsAffected()
	if err != nil { return err }
	if count == 0 { return sql.ErrNoRows }
	return nil
}

func (p *Postgres) AddEnquiryNote(ctx context.Context, enquiryID int64, note string) (EnquiryNote, error) {
	var item EnquiryNote
	err := p.db.QueryRowContext(ctx, `INSERT INTO nexora_enquiry_notes (enquiry_id,note)
		SELECT id,$2 FROM nexora_enquiries WHERE id=$1
		RETURNING id,enquiry_id,note,created_at`, enquiryID,note).Scan(&item.ID,&item.EnquiryID,&item.Note,&item.CreatedAt)
	return item, err
}

func (p *Postgres) ListEnquiryNotes(ctx context.Context, enquiryID int64) ([]EnquiryNote, error) {
	var exists bool
	if err := p.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM nexora_enquiries WHERE id=$1)`, enquiryID).Scan(&exists); err != nil { return nil,err }
	if !exists { return nil,sql.ErrNoRows }
	rows, err := p.db.QueryContext(ctx, `SELECT id,enquiry_id,note,created_at FROM nexora_enquiry_notes
		WHERE enquiry_id=$1 ORDER BY created_at DESC,id DESC LIMIT 100`, enquiryID)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]EnquiryNote,0)
	for rows.Next() {
		var item EnquiryNote
		if err := rows.Scan(&item.ID,&item.EnquiryID,&item.Note,&item.CreatedAt); err != nil { return nil,err }
		items = append(items,item)
	}
	return items, rows.Err()
}

func (p *Postgres) AddEnquiryReminder(ctx context.Context, enquiryID int64, title string, dueAt time.Time) (EnquiryReminder, error) {
	var item EnquiryReminder
	err := p.db.QueryRowContext(ctx, `INSERT INTO nexora_enquiry_reminders (enquiry_id,title,due_at)
		SELECT id,$2,$3 FROM nexora_enquiries WHERE id=$1
		RETURNING id,enquiry_id,title,due_at,completed,created_at`, enquiryID,title,dueAt).Scan(&item.ID,&item.EnquiryID,&item.Title,&item.DueAt,&item.Completed,&item.CreatedAt)
	return item,err
}

func (p *Postgres) ListEnquiryReminders(ctx context.Context, enquiryID int64) ([]EnquiryReminder, error) {
	var exists bool
	if err := p.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM nexora_enquiries WHERE id=$1)`,enquiryID).Scan(&exists); err != nil { return nil,err }
	if !exists { return nil,sql.ErrNoRows }
	rows,err := p.db.QueryContext(ctx, `SELECT id,enquiry_id,title,due_at,completed,created_at FROM nexora_enquiry_reminders WHERE enquiry_id=$1 ORDER BY completed ASC,due_at ASC LIMIT 100`,enquiryID)
	if err != nil { return nil,err }
	defer rows.Close()
	items := make([]EnquiryReminder,0)
	for rows.Next() { var item EnquiryReminder; if err := rows.Scan(&item.ID,&item.EnquiryID,&item.Title,&item.DueAt,&item.Completed,&item.CreatedAt); err != nil { return nil,err }; items=append(items,item) }
	return items,rows.Err()
}

func (p *Postgres) SetEnquiryReminderCompleted(ctx context.Context, enquiryID, reminderID int64, completed bool) error {
	result,err := p.db.ExecContext(ctx,`UPDATE nexora_enquiry_reminders SET completed=$1 WHERE id=$2 AND enquiry_id=$3`,completed,reminderID,enquiryID)
	if err != nil { return err }; count,err := result.RowsAffected(); if err != nil { return err }; if count==0 { return sql.ErrNoRows }; return nil
}

func (p *Postgres) ConvertEnquiryToClient(ctx context.Context, enquiryID int64) (Client, error) {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil { return Client{}, err }
	defer tx.Rollback()
	var client Client
	err = tx.QueryRowContext(ctx, `INSERT INTO nexora_clients (name,email,company)
		SELECT name,LOWER(TRIM(email)),company FROM nexora_enquiries WHERE id=$1
		ON CONFLICT (email) DO UPDATE SET
			name=EXCLUDED.name,
			company=CASE WHEN EXCLUDED.company <> '' THEN EXCLUDED.company ELSE nexora_clients.company END
		RETURNING id,name,email,company,created_at`, enquiryID).Scan(&client.ID,&client.Name,&client.Email,&client.Company,&client.CreatedAt)
	if err != nil { return Client{}, err }
	result, err := tx.ExecContext(ctx, `UPDATE nexora_enquiries SET client_id=$1 WHERE id=$2`, client.ID, enquiryID)
	if err != nil { return Client{}, err }
	count, err := result.RowsAffected()
	if err != nil { return Client{}, err }
	if count == 0 { return Client{}, sql.ErrNoRows }
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM nexora_enquiries WHERE client_id=$1`, client.ID).Scan(&client.EnquiryCount); err != nil { return Client{}, err }
	if err := tx.Commit(); err != nil { return Client{}, err }
	return client, nil
}

func (p *Postgres) ListClients(ctx context.Context) ([]Client, error) {
	rows, err := p.db.QueryContext(ctx, `SELECT c.id,c.name,c.email,c.company,c.created_at,COUNT(e.id)
		FROM nexora_clients c LEFT JOIN nexora_enquiries e ON e.client_id=c.id
		GROUP BY c.id ORDER BY c.created_at DESC LIMIT 200`)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Client,0)
	for rows.Next() {
		var item Client
		if err := rows.Scan(&item.ID,&item.Name,&item.Email,&item.Company,&item.CreatedAt,&item.EnquiryCount); err != nil { return nil,err }
		items=append(items,item)
	}
	return items,rows.Err()
}
