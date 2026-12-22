-- +goose Up
-- Web Series navigation is driven by the active content_types table. Restore
-- the category without assuming that a legacy playback type ID is a DB ID.
UPDATE public.content_types
SET name = 'Web Series', title = 'Web Series', is_active = true, updated_at = NOW()
WHERE slug = 'series';

INSERT INTO public.content_types (slug, name, title, is_active, created_at, updated_at)
SELECT 'series', 'Web Series', 'Web Series', true, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM public.content_types WHERE slug = 'series');

UPDATE public.contents c
SET content_type_id = ct.id, updated_at = NOW()
FROM (SELECT id FROM public.content_types WHERE slug = 'series' ORDER BY id LIMIT 1) ct
WHERE c.content_type_id IS DISTINCT FROM ct.id
AND (
  REGEXP_REPLACE(UPPER(COALESCE(c.content_type, '')), '[[:space:]_-]+', '', 'g')
      IN ('SERIES','WEBSERIES','TVSERIES','SHOW','SHOWS','TVSHOW','TVSHOWS','WEBSHOW','WEBSHOWS')
  OR REGEXP_REPLACE(UPPER(COALESCE(c.type, '')), '[[:space:]_-]+', '', 'g')
      IN ('SERIES','WEBSERIES','TVSERIES','SHOW','SHOWS','TVSHOW','TVSHOWS','WEBSHOW','WEBSHOWS')
);

-- +goose Down
-- Do not delete the taxonomy or orphan content references on rollback.
SELECT 1;
