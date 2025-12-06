package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	chi "github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/justinndidit/go-ai-doc/internal/models"
	"github.com/justinndidit/go-ai-doc/internal/repository"
	"github.com/justinndidit/go-ai-doc/internal/services/llm"
	"github.com/justinndidit/go-ai-doc/internal/services/minio"
	"github.com/justinndidit/go-ai-doc/internal/util"
)

const maxUploadSize = 5 << 20 // 5MB

type Handler struct {
	repo        *repository.Repo
	minioClient *minio.MinioClient
	llmClient   *llm.LLMService
}

func NewHandler(repo *repository.Repo, minioClient *minio.MinioClient, llmClient *llm.LLMService) *Handler {
	return &Handler{
		repo:        repo,
		minioClient: minioClient,
		llmClient:   llmClient,
	}
}

func (h *Handler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse multipart form with max size
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		util.RespondError(w, http.StatusBadRequest, "File too large or invalid form data", err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		util.RespondError(w, http.StatusBadRequest, "No file uploaded", err.Error())
		return
	}
	defer file.Close()

	// Validate file type
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != fmt.Sprintf(".%s", models.PDF) && ext != fmt.Sprintf(".%s", models.DOCX) {
		util.RespondError(w, http.StatusBadRequest, "Invalid file type. Only PDF and DOCX are supported", "Invalid file type")
		return
	}

	// Validate file size
	if header.Size > maxUploadSize {
		util.RespondError(w, http.StatusBadRequest, "File too large. Maximum size is 5MB", "")
		return
	}

	// Generate unique file path
	timestamp := time.Now().Unix()
	filePath := fmt.Sprintf("documents/%d_%s", timestamp, header.Filename)

	// Upload to MinIO
	fileURL, err := h.minioClient.Upload(filePath, file, header.Size, header.Header.Get("Content-Type"))
	if err != nil {
		log.Printf("MinIO upload error: %v", err)
		util.RespondError(w, http.StatusInternalServerError, "Failed to upload file", err.Error())
		return
	}

	// Extract text from document
	file.Seek(0, 0) // Reset file pointer
	extractedText, err := util.ExtractText(file, ext)
	if err != nil {
		log.Printf("Text extraction error: %v", err)
		util.RespondError(w, http.StatusInternalServerError, "Failed to extract text from document", err.Error())
		return
	}

	// Create document record
	doc := models.Document{
		FileName:      header.Filename,
		FileType:      strings.TrimPrefix(ext, "."),
		FileSize:      header.Size,
		FilePath:      &filePath,
		FileURL:       &fileURL,
		ExtractedText: extractedText,
		TextLength:    len(extractedText),
	}

	if err := h.repo.CreateDocument(ctx, &doc); err != nil {
		log.Printf("Database error: %v", err)
		util.RespondError(w, http.StatusInternalServerError, "Failed to save document", err.Error())
		return
	}

	util.RespondSuccess(w, http.StatusCreated, "Document uploaded successfully. Use /documents/{id}/analyze to analyze it.", models.UploadResponse{
		ID:         doc.ID,
		FileName:   doc.FileName,
		FileType:   doc.FileType,
		FileSize:   doc.FileSize,
		FileURL:    doc.FileURL,
		TextLength: doc.TextLength,
	})
}

func (h *Handler) AnalyzeDocument(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	docIDStr := chi.URLParam(r, "id")
	docID, err := strconv.ParseUint(docIDStr, 10, 32)
	if err != nil {
		util.RespondError(w, http.StatusBadRequest, "Invalid document ID", err.Error())
		return
	}

	// Get document
	doc, err := h.repo.GetDocumentByID(ctx, uint(docID))
	if err != nil {
		if err == pgx.ErrNoRows {
			util.RespondError(w, http.StatusNotFound, "Document not found", err.Error())
			return
		}
		util.RespondError(w, http.StatusInternalServerError, "Failed to fetch document", err.Error())
		return
	}

	// Check if already analyzed
	existingAnalysis, err := h.repo.GetAnalysisByDocumentID(ctx, uint(docID))
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, "Failed to check analysis status", err.Error())
		return
	}

	if existingAnalysis != nil {
		util.RespondSuccess(w, http.StatusOK, "Document already analyzed", models.AnalysisResponse{
			ID:     existingAnalysis.ID,
			Status: existingAnalysis.Status,
		})
		return
	}

	// Create analysis record
	analysis := models.Analysis{
		DocumentID: doc.ID,
		Status:     models.PROCESSING,
		Summary:    "",
		Metadata:   make(map[string]interface{}),
	}

	if err := h.repo.CreateAnalysis(ctx, &analysis); err != nil {
		log.Printf("Failed to create analysis: %v", err)
		util.RespondError(w, http.StatusInternalServerError, "Failed to create analysis", err.Error())
		return
	}

	// Process asynchronously
	go h.processAnalysis(context.Background(), *doc, &analysis)

	util.RespondSuccess(w, http.StatusAccepted, "Analysis started. Check back later for results.", models.AnalysisResponse{
		ID:     analysis.ID,
		Status: models.PROCESSING,
	})
}

func (h *Handler) GetDocument(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	docIDStr := chi.URLParam(r, "id")
	docID, err := strconv.ParseUint(docIDStr, 10, 32)
	if err != nil {
		util.RespondError(w, http.StatusBadRequest, "Invalid document ID", err.Error())
		return
	}

	doc, err := h.repo.GetDocumentWithAnalysis(ctx, uint(docID))
	if err != nil {
		if err == pgx.ErrNoRows {
			util.RespondError(w, http.StatusNotFound, "Document not found", err.Error())
			return
		}
		util.RespondError(w, http.StatusInternalServerError, "Failed to fetch document", err.Error())
		return
	}

	util.RespondSuccess(w, http.StatusOK, "Document retrieved successfully", doc)
}

func (h *Handler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse pagination parameters
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	// Set defaults
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	documents, total, err := h.repo.ListDocumentsWithAnalysis(ctx, offset, pageSize)
	if err != nil {
		log.Printf("Failed to list documents: %v", err)
		util.RespondError(w, http.StatusInternalServerError, "Failed to fetch documents", err.Error())
		return
	}

	totalPages := (total + int64(pageSize) - 1) / int64(pageSize)

	util.RespondSuccess(w, http.StatusOK, "Documents Retrieved successfully", map[string]interface{}{
		"documents": documents,
		"pagination": map[string]interface{}{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

func (h *Handler) processAnalysis(ctx context.Context, doc models.Document, analysis *models.Analysis) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in processAnalysis: %v", r)
			analysis.Status = "failed"
			analysis.Error = fmt.Sprintf("Panic: %v", r)
			h.repo.UpdateAnalysis(ctx, analysis)
		}
	}()

	// Call LLM for analysis
	result, err := h.llmClient.Analyze(context.Background(), doc.ExtractedText)
	if err != nil {
		log.Printf("LLM analysis error: %v", err)
		analysis.Status = "failed"
		analysis.Error = err.Error()
		h.repo.UpdateAnalysis(ctx, analysis)
		return
	}

	// Update analysis
	now := time.Now()
	analysis.Summary = result.Summary
	analysis.DocumentType = result.DocumentType
	analysis.Metadata = result.Metadata
	analysis.Status = "completed"
	analysis.ProcessedAt = &now

	if err := h.repo.UpdateAnalysis(ctx, analysis); err != nil {
		log.Printf("Failed to save analysis: %v", err)
		return
	}

	log.Printf("Analysis completed for document ID %d", doc.ID)
}
