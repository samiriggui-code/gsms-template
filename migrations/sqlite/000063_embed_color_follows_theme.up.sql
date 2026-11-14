-- See migrations/versioned/000146: the old default blue now follows the workspace theme.
UPDATE embed_channels SET primary_color = '' WHERE lower(primary_color) = '#0051ff';
