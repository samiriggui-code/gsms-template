-- Memory layer 2: hand-made projects whose brief the assistant keeps up to
-- date from linked conversations, and automatic themes grouping a memory
-- space's notes. Additive only.
DO $$ BEGIN RAISE NOTICE '[Migration 000136] Creating memory_projects / memory_project_sessions / memory_themes...'; END $$;

CREATE TABLE IF NOT EXISTS memory_projects (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id INTEGER NOT NULL,
    name VARCHAR(200) NOT NULL,
    description TEXT,
    agent_id VARCHAR(64),
    brief TEXT,
    brief_updated_at TIMESTAMP,
    brief_edited_at TIMESTAMP,
    source_cursor TIMESTAMP,
    pending_since TIMESTAMP,
    last_error TEXT,
    created_by VARCHAR(64),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_memory_projects_tenant_id ON memory_projects(tenant_id);
CREATE INDEX IF NOT EXISTS idx_memory_projects_agent_id ON memory_projects(agent_id);

CREATE TABLE IF NOT EXISTS memory_project_sessions (
    tenant_id INTEGER NOT NULL,
    project_id VARCHAR(36) NOT NULL,
    session_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (project_id, session_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_mps_tenant_session ON memory_project_sessions(tenant_id, session_id);

CREATE TABLE IF NOT EXISTS memory_themes (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id INTEGER NOT NULL,
    subject_id VARCHAR(512) NOT NULL,
    title VARCHAR(200) NOT NULL,
    summary TEXT,
    item_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_memory_themes_subject ON memory_themes(tenant_id, subject_id);

CREATE TABLE IF NOT EXISTS memory_themes_state (
    tenant_id INTEGER NOT NULL,
    subject_id VARCHAR(512) NOT NULL,
    built_at TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, subject_id)
);
