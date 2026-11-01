-- Uploaded avatars do not fit VARCHAR(500); clear them before narrowing back.
UPDATE users SET avatar = '' WHERE length(avatar) > 500;
ALTER TABLE users ALTER COLUMN avatar TYPE VARCHAR(500);
