-- « Proposer la lecture à voix haute » : chaque exécution réussie envoie une notification « brief prêt » qui ouvre
-- la conversation de l'exécution et propose la lecture à voix haute (rien n'est lu sans clic). Ajout pur.
DO $$ BEGIN RAISE NOTICE '[Migration 000138] Adding automations.announce_by_voice...'; END $$;
ALTER TABLE automations ADD COLUMN IF NOT EXISTS announce_by_voice BOOLEAN NOT NULL DEFAULT FALSE;
