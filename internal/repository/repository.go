package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/justinndidit/go-ai-doc/internal/models"
	"github.com/rs/zerolog"
)

type Repo struct {
	logger *zerolog.Logger
	pool   *pgxpool.Pool
}

func New(logger *zerolog.Logger, pool *pgxpool.Pool) *Repo {
	return &Repo{
		logger: logger,
		pool:   pool,
	}
}

// Document operations
func (r *Repo) CreateDocument(ctx context.Context, doc *models.Document) error {
	query := `
		INSERT INTO documents (file_name, file_type, file_size, file_path, file_url, extracted_text, text_length, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	err := r.pool.QueryRow(ctx, query,
		doc.FileName,
		doc.FileType,
		doc.FileSize,
		doc.FilePath,
		doc.FileURL,
		doc.ExtractedText,
		doc.TextLength,
	).Scan(&doc.ID, &doc.CreatedAt, &doc.UpdatedAt)

	if err != nil {
		r.logger.Error().Err(err).Msg("failed to create document")
		return fmt.Errorf("failed to create document: %w", err)
	}

	return nil
}

func (r *Repo) GetDocumentByID(ctx context.Context, id uint) (*models.Document, error) {
	var doc models.Document

	query := `
		SELECT id, created_at, updated_at, deleted_at, file_name, file_type, file_size,
		       file_path, file_url, extracted_text, text_length
		FROM documents
		WHERE id = $1 AND deleted_at IS NULL
	`

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&doc.ID,
		&doc.CreatedAt,
		&doc.UpdatedAt,
		&doc.DeletedAt,
		&doc.FileName,
		&doc.FileType,
		&doc.FileSize,
		&doc.FilePath,
		&doc.FileURL,
		&doc.ExtractedText,
		&doc.TextLength,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("document not found")
		}
		r.logger.Error().Err(err).Uint("id", id).Msg("failed to get document")
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	return &doc, nil
}

func (r *Repo) ListDocuments(ctx context.Context, offset, limit int) ([]models.Document, int64, error) {
	var documents []models.Document

	query := `
		SELECT id, created_at, updated_at, deleted_at, file_name, file_type, file_size,
		       file_path, file_url, extracted_text, text_length
		FROM documents
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		r.logger.Error().Err(err).Msg("failed to list documents")
		return nil, 0, fmt.Errorf("failed to list documents: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var doc models.Document
		err = rows.Scan(
			&doc.ID,
			&doc.CreatedAt,
			&doc.UpdatedAt,
			&doc.DeletedAt,
			&doc.FileName,
			&doc.FileType,
			&doc.FileSize,
			&doc.FilePath,
			&doc.FileURL,
			&doc.ExtractedText,
			&doc.TextLength,
		)
		if err != nil {
			r.logger.Error().Err(err).Msg("failed to scan document")
			continue
		}
		documents = append(documents, doc)
	}

	if err = rows.Err(); err != nil {
		r.logger.Error().Err(err).Msg("error iterating documents")
		return nil, 0, fmt.Errorf("error iterating documents: %w", err)
	}

	// Get total count
	var total int64
	countQuery := `SELECT COUNT(*) FROM documents WHERE deleted_at IS NULL`
	err = r.pool.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		r.logger.Error().Err(err).Msg("failed to count documents")
		return nil, 0, fmt.Errorf("failed to count documents: %w", err)
	}

	return documents, total, nil
}

// Analysis operations
func (r *Repo) CreateAnalysis(ctx context.Context, analysis *models.Analysis) error {
	metadataJSON, err := json.Marshal(analysis.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO analyses (document_id, summary, document_type, metadata, status, error, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	err = r.pool.QueryRow(ctx, query,
		analysis.DocumentID,
		analysis.Summary,
		analysis.DocumentType,
		metadataJSON,
		analysis.Status,
		analysis.Error,
	).Scan(&analysis.ID, &analysis.CreatedAt, &analysis.UpdatedAt)

	if err != nil {
		r.logger.Error().Err(err).Uint("document_id", analysis.DocumentID).Msg("failed to create analysis")
		return fmt.Errorf("failed to create analysis: %w", err)
	}

	return nil
}

func (r *Repo) GetAnalysisByDocumentID(ctx context.Context, documentID uint) (*models.Analysis, error) {
	var analysis models.Analysis
	var metadataJSON []byte

	query := `
		SELECT id, created_at, updated_at, deleted_at, document_id, summary,
		       document_type, metadata, status, error, processed_at
		FROM analyses
		WHERE document_id = $1 AND deleted_at IS NULL
	`

	err := r.pool.QueryRow(ctx, query, documentID).Scan(
		&analysis.ID,
		&analysis.CreatedAt,
		&analysis.UpdatedAt,
		&analysis.DeletedAt,
		&analysis.DocumentID,
		&analysis.Summary,
		&analysis.DocumentType,
		&metadataJSON,
		&analysis.Status,
		&analysis.Error,
		&analysis.ProcessedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // No analysis found is not an error
		}
		r.logger.Error().Err(err).Uint("document_id", documentID).Msg("failed to get analysis")
		return nil, fmt.Errorf("failed to get analysis: %w", err)
	}

	// Unmarshal metadata
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &analysis.Metadata); err != nil {
			r.logger.Error().Err(err).Msg("failed to unmarshal metadata")
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	} else {
		analysis.Metadata = make(map[string]interface{})
	}

	return &analysis, nil
}

func (r *Repo) UpdateAnalysis(ctx context.Context, analysis *models.Analysis) error {
	metadataJSON, err := json.Marshal(analysis.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		UPDATE analyses
		SET summary = $1, document_type = $2, metadata = $3, status = $4,
		    error = $5, processed_at = $6, updated_at = NOW()
		WHERE id = $7
	`

	result, err := r.pool.Exec(ctx, query,
		analysis.Summary,
		analysis.DocumentType,
		metadataJSON,
		analysis.Status,
		analysis.Error,
		analysis.ProcessedAt,
		analysis.ID,
	)

	if err != nil {
		r.logger.Error().Err(err).Uint("id", analysis.ID).Msg("failed to update analysis")
		return fmt.Errorf("failed to update analysis: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("analysis not found")
	}

	return nil
}

func (r *Repo) GetDocumentWithAnalysis(ctx context.Context, id uint) (*models.Document, error) {
	doc, err := r.GetDocumentByID(ctx, id)
	if err != nil {
		return nil, err
	}

	analysis, err := r.GetAnalysisByDocumentID(ctx, id)
	if err != nil {
		return nil, err
	}

	doc.Analysis = analysis
	return doc, nil
}

func (r *Repo) ListDocumentsWithAnalysis(ctx context.Context, offset, limit int) ([]models.Document, int64, error) {
	documents, total, err := r.ListDocuments(ctx, offset, limit)
	if err != nil {
		return nil, 0, err
	}

	// Load analyses for all documents
	for i := range documents {
		analysis, err := r.GetAnalysisByDocumentID(ctx, documents[i].ID)
		if err != nil {
			r.logger.Warn().Err(err).Uint("document_id", documents[i].ID).Msg("failed to load analysis")
			continue
		}
		documents[i].Analysis = analysis
	}

	return documents, total, nil
}

// Helper method to run migrations
func (r *Repo) RunMigrations(ctx context.Context) error {
	migrations := []string{
		// Create documents table
		`CREATE TABLE IF NOT EXISTS documents (
			id SERIAL PRIMARY KEY,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMP,
			file_name VARCHAR(255) NOT NULL,
			file_type VARCHAR(50) NOT NULL,
			file_size BIGINT NOT NULL,
			file_path TEXT,
			file_url TEXT,
			extracted_text TEXT,
			text_length INTEGER DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_documents_deleted_at ON documents(deleted_at)`,

		// Create analyses table
		`CREATE TABLE IF NOT EXISTS analyses (
			id SERIAL PRIMARY KEY,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMP,
			document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
			summary TEXT,
			document_type VARCHAR(100),
			metadata JSONB,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			error TEXT,
			processed_at TIMESTAMP,
			CONSTRAINT unique_document_analysis UNIQUE(document_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_analyses_deleted_at ON analyses(deleted_at)`,
		`CREATE INDEX IF NOT EXISTS idx_analyses_document_id ON analyses(document_id)`,
		`CREATE INDEX IF NOT EXISTS idx_analyses_status ON analyses(status)`,
	}

	for _, migration := range migrations {
		if _, err := r.pool.Exec(ctx, migration); err != nil {
			r.logger.Error().Err(err).Str("migration", migration).Msg("migration failed")
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	r.logger.Info().Msg("migrations completed successfully")
	return nil
}

// Health check
func (r *Repo) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return r.pool.Ping(ctx)
}
