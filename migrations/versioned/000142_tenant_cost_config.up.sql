DO $$ BEGIN RAISE NOTICE '[Migration 000142] Adding tenants.cost_config...'; END $$;

-- Tableau de bord des coûts : devise et prix par million de jetons de chaque
-- modèle, saisis par l'administrateur de l'espace. Vide = jetons seulement.
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS cost_config JSONB;
