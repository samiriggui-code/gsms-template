DO $$ BEGIN RAISE NOTICE '[Migration 000140] Adding tenants.guardrails_config...'; END $$;

-- Garde-fous de l'espace : mode (off, log, block), détections actives, termes
-- refusés et message de refus. Vide = réglage par défaut. Ajout pur.
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS guardrails_config JSONB;
