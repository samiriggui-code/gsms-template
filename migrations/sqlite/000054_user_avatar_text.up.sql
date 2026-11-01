-- SQLite does not enforce VARCHAR lengths: users.avatar already holds
-- uploaded data-URL avatars. Kept so both migration trees stay in step (000137).
SELECT 1;
