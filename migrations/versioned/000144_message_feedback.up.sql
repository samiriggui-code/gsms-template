-- Retours sur les réponses : pouce haut/bas, commentaire et réponse corrigée,
-- revus dans Pilotage puis ajoutés aux questions de test ou à une FAQ.
-- Ajout pur.
DO $$ BEGIN RAISE NOTICE '[Migration 000144] Creating message_feedback...'; END $$;

CREATE TABLE IF NOT EXISTS message_feedback (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    session_id VARCHAR(36) NOT NULL,
    message_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL DEFAULT '',
    agent_id VARCHAR(36) NOT NULL DEFAULT '',
    rating INTEGER NOT NULL,
    comment TEXT NOT NULL DEFAULT '',
    corrected_answer TEXT NOT NULL DEFAULT '',
    question TEXT NOT NULL DEFAULT '',
    answer TEXT NOT NULL DEFAULT '',
    sources JSONB NOT NULL DEFAULT '[]',
    status VARCHAR(16) NOT NULL DEFAULT 'new',
    eval_set_id VARCHAR(36) NOT NULL DEFAULT '',
    faq_base_id VARCHAR(36) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_message_feedback_owner ON message_feedback(tenant_id, message_id, user_id);
CREATE INDEX IF NOT EXISTS idx_message_feedback_tenant_updated ON message_feedback(tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_message_feedback_session ON message_feedback(tenant_id, session_id);
