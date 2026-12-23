-- +goose Up
CREATE TABLE showcase_documents (
    id smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    draft jsonb NOT NULL DEFAULT '{"sections":[]}'::jsonb,
    published jsonb NOT NULL DEFAULT '{"sections":[]}'::jsonb,
    draft_version bigint NOT NULL DEFAULT 0,
    published_version bigint NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);
INSERT INTO showcase_documents (id, draft) VALUES (1,
    '{"sections":[{"id":"hero","name":"Hero","height":650,"elements":[{"id":"hero-title","type":"text","title":{"vi":"Bộ sưu tập nghệ thuật","en":"Art collection","zh":"艺术作品集"},"description":{"vi":"Kéo thả để khám phá","en":"Drag to explore","zh":"拖动探索"},"effectId":"fade","desktop":{"x":8,"y":18,"w":48,"h":38,"rotation":0},"tablet":{"x":7,"y":12,"w":86,"h":34,"rotation":0},"zIndex":1}]}]}'::jsonb);
UPDATE showcase_documents SET published=draft, published_at=now() WHERE id=1;

-- +goose Down
DROP TABLE showcase_documents;
