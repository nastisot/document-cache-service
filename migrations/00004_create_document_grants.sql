-- +goose Up
CREATE TABLE document_grants (
    document_id UUID NOT NULL
        REFERENCES documents(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    PRIMARY KEY (document_id, user_id)
);

CREATE INDEX idx_document_grants_user_id
    ON document_grants (user_id);

-- +goose Down
DROP TABLE document_grants;