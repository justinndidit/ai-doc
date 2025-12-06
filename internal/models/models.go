package models

import (
	"time"
)

const (
	PDF  string = "pdf"
	DOCX string = "docx"

	PROCESSING string = "processing"
	PENDING    string = "pending"
	COMPLETED  string = "completed"
	FAILED     string = "failed"
)

type Document struct {
	ID            uint       `db:"id" json:"id"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at" json:"-"`
	FileName      string     `db:"file_name" json:"file_name"`
	FileType      string     `db:"file_type" json:"file_type"` // pdf, docx
	FileSize      int64      `db:"file_size" json:"file_size"`
	FilePath      *string    `db:"file_path" json:"file_path"` // MinIO path
	FileURL       *string    `db:"file_url" json:"file_url"`
	ExtractedText string     `db:"extracted_text" json:"extracted_text,omitempty"`
	TextLength    int        `db:"text_length" json:"text_length"`
	Analysis      *Analysis  `db:"-" json:"analysis,omitempty"`
}

type Analysis struct {
	ID           uint                   `db:"id" json:"id"`
	CreatedAt    time.Time              `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time              `db:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time             `db:"deleted_at" json:"-"`
	DocumentID   uint                   `db:"document_id" json:"document_id"`
	Summary      string                 `db:"summary" json:"summary"`
	DocumentType string                 `db:"document_type" json:"document_type"` // invoice, cv, report, letter, etc.
	Metadata     map[string]interface{} `db:"metadata" json:"metadata"`
	Status       string                 `db:"status" json:"status"` // pending, processing, completed, failed
	Error        string                 `db:"error" json:"error,omitempty"`
	ProcessedAt  *time.Time             `db:"processed_at" json:"processed_at,omitempty"`
}

// Response DTOs
type UploadResponse struct {
	ID         uint    `json:"id"`
	FileName   string  `json:"file_name"`
	FileType   string  `json:"file_type"`
	FileSize   int64   `json:"file_size"`
	FileURL    *string `json:"file_url"`
	TextLength int     `json:"text_length"`
	Message    string  `json:"message"`
}

type AnalysisResponse struct {
	ID      uint   `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type DocumentDetailResponse struct {
	Document
	Analysis *Analysis `json:"analysis,omitempty"`
}
