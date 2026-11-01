-- Users can upload their own avatar: the browser stores a small resized image
-- as a data URL, which does not fit the former VARCHAR(500).
DO $$ BEGIN RAISE NOTICE '[Migration 000137] Widening users.avatar to TEXT...'; END $$;
ALTER TABLE users ALTER COLUMN avatar TYPE TEXT;
