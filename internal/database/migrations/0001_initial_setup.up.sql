-- migrations/0001_initial_setup.up.sql
-- NOTE: Database 'ai-doc' should already be created by Docker/POSTGRES_DB env var
-- Do NOT include CREATE DATABASE in migrations!

-- Create update timestamp function
CREATE OR REPLACE FUNCTION update_timestamp()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;