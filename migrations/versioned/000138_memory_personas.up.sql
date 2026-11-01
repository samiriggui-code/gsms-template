-- Migration: 000138_memory_personas
-- Memory layer 3: the long-term profile of a memory space. A person gets a
-- profile (who they are, how to answer them); the team scope gets its
-- operating doctrine. One row per memory space.
DO $$ BEGIN RAISE NOTICE '[Migration 000138] Creating memory_personas...'; END $$;

CREATE TABLE IF NOT EXISTS memory_personas (
    tenant_id INTEGER NOT NULL,
    subject_id VARCHAR(512) NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    edited_at TIMESTAMP,
    built_at TIMESTAMP,
    notes_at_build INTEGER NOT NULL DEFAULT 0,
    checked_at TIMESTAMP,
    last_error TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (tenant_id, subject_id)
);
