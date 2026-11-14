DO $$ BEGIN RAISE NOTICE '[Migration 000146] Embed channels: old default blue now follows the workspace theme...'; END $$;

-- The channel form used to save the theme colour of the moment (#0051ff, the
-- former brand blue) as the bubble colour, so the bubble ignored later theme
-- changes. An empty colour means "follow the workspace theme".
UPDATE embed_channels SET primary_color = '' WHERE lower(primary_color) = '#0051ff';
