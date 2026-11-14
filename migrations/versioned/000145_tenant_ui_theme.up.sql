DO $$ BEGIN RAISE NOTICE '[Migration 000145] Adding tenants.ui_theme_config...'; END $$;

-- Thème de couleurs de l'espace (Paramètres → Paramètres généraux), choisi par
-- l'admin et appliqué à tous les membres et à la bulle intégrée. Vide = thème
-- par défaut du front. Ajout pur.
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS ui_theme_config JSONB;
