-- +goose Up
CREATE TABLE documents
(
    id          UUID PRIMARY KEY,
    owner_id    BIGINT       NOT NULL
        REFERENCES users (id) ON DELETE RESTRICT,
    name        VARCHAR(255) NOT NULL,
    mime_type   TEXT         NOT NULL,
    is_public   BOOLEAN      NOT NULL DEFAULT FALSE,
    json_data   JSONB,
    storage_key TEXT UNIQUE,
    file_size   BIGINT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT documents_content_check
        CHECK (
            json_data IS NOT NULL
                OR storage_key IS NOT NULL
            ),
    CONSTRAINT documents_file_metadata_check
        CHECK (
            (storage_key IS NULL AND file_size IS NULL)
                OR
            (
                storage_key IS NOT NULL
                    AND file_size IS NOT NULL
                    AND file_size >= 0
                )
            )
);

CREATE INDEX idx_documents_owner_name_created
    ON documents (
        owner_id,
        name ASC,
        created_at DESC,
        id ASC
    );

-- +goose Down
DROP TABLE documents;