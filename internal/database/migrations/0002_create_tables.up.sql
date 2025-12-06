CREATE TABLE IF NOT EXISTS documents (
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
		);

CREATE TABLE IF NOT EXISTS analyses (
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
);

CREATE INDEX IF NOT EXISTS idx_documents_deleted_at ON documents(deleted_at);
CREATE INDEX IF NOT EXISTS idx_analyses_deleted_at ON analyses(deleted_at);
CREATE INDEX IF NOT EXISTS idx_analyses_document_id ON analyses(document_id);
CREATE INDEX IF NOT EXISTS idx_analyses_status ON analyses(status);
