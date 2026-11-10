-- Évaluations : jeux de questions de référence par espace, campagnes et
-- résultats par question. Ajout pur.
DO $$ BEGIN RAISE NOTICE '[Migration 000141] Creating eval_sets / eval_cases / eval_runs / eval_results...'; END $$;

CREATE TABLE IF NOT EXISTS eval_sets (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    name VARCHAR(120) NOT NULL,
    agent_id VARCHAR(36) NOT NULL DEFAULT '',
    created_by VARCHAR(36) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_eval_sets_tenant_id ON eval_sets(tenant_id);

CREATE TABLE IF NOT EXISTS eval_cases (
    id VARCHAR(36) PRIMARY KEY,
    set_id VARCHAR(36) NOT NULL REFERENCES eval_sets(id) ON DELETE CASCADE,
    tenant_id BIGINT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    question TEXT NOT NULL,
    expected_answer TEXT NOT NULL DEFAULT '',
    expected_sources JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_eval_cases_set_id ON eval_cases(set_id);

CREATE TABLE IF NOT EXISTS eval_runs (
    id VARCHAR(36) PRIMARY KEY,
    set_id VARCHAR(36) NOT NULL REFERENCES eval_sets(id) ON DELETE CASCADE,
    tenant_id BIGINT NOT NULL,
    agent_id VARCHAR(36) NOT NULL DEFAULT '',
    agent_name VARCHAR(255) NOT NULL DEFAULT '',
    status VARCHAR(16) NOT NULL,
    use_judge BOOLEAN NOT NULL DEFAULT FALSE,
    total INTEGER NOT NULL DEFAULT 0,
    finished INTEGER NOT NULL DEFAULT 0,
    summary JSONB NOT NULL DEFAULT '{}',
    error TEXT NOT NULL DEFAULT '',
    started_by VARCHAR(36) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    finished_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_eval_runs_set_id ON eval_runs(set_id);
CREATE INDEX IF NOT EXISTS idx_eval_runs_tenant_id ON eval_runs(tenant_id);

CREATE TABLE IF NOT EXISTS eval_results (
    id VARCHAR(36) PRIMARY KEY,
    run_id VARCHAR(36) NOT NULL REFERENCES eval_runs(id) ON DELETE CASCADE,
    case_id VARCHAR(36) NOT NULL DEFAULT '',
    tenant_id BIGINT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    question TEXT NOT NULL,
    answer TEXT NOT NULL DEFAULT '',
    sources JSONB NOT NULL DEFAULT '[]',
    source_hit BOOLEAN,
    coverage DOUBLE PRECISION,
    judge_score INTEGER,
    judge_reason TEXT NOT NULL DEFAULT '',
    duration_ms BIGINT NOT NULL DEFAULT 0,
    tokens INTEGER NOT NULL DEFAULT 0,
    error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_eval_results_run_id ON eval_results(run_id);
