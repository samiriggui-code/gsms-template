-- Emplacements du site livré avec GsKnora (page d'accueil, documentation) où le canal s'affiche. Ajout pur.
DO $$ BEGIN RAISE NOTICE '[Migration 000139] Adding embed_channels.site_placements...'; END $$;
ALTER TABLE embed_channels ADD COLUMN IF NOT EXISTS site_placements JSONB NOT NULL DEFAULT '[]';
