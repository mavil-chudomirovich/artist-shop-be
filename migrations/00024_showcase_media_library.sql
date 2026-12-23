-- +goose Up
CREATE TABLE showcase_media_assets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    public_id text,
    url text NOT NULL UNIQUE,
    original_name text NOT NULL DEFAULT 'showcase-image' CHECK (char_length(original_name) BETWEEN 1 AND 255),
    width integer NOT NULL DEFAULT 0 CHECK (width >= 0),
    height integer NOT NULL DEFAULT 0 CHECK (height >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    archived_at timestamptz,
    CHECK (url ~ '^https://res\.cloudinary\.com/')
);

WITH referenced_urls AS (
    SELECT DISTINCT trim(BOTH '"' FROM value::text) AS url
    FROM showcase_documents document
    CROSS JOIN LATERAL jsonb_path_query(
        jsonb_build_array(document.draft, document.published),
        '$[*].sections[*].elements[*].** ? (@.type() == "string" && @ like_regex "^https://res\\.cloudinary\\.com/")'
    ) AS value
)
INSERT INTO showcase_media_assets (url, original_name)
SELECT url, 'Ảnh trưng bày hiện có'
FROM referenced_urls
WHERE url <> ''
ON CONFLICT (url) DO NOTHING;

CREATE INDEX showcase_media_assets_active_created_idx
    ON showcase_media_assets (created_at DESC)
    WHERE archived_at IS NULL;

-- +goose Down
DROP TABLE showcase_media_assets;
