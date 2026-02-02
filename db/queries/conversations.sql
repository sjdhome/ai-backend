-- name: CreateConversation :one
INSERT INTO conversations (id, title, model, metadata, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: CreateConversationWithUser :one
INSERT INTO conversations (id, title, model, metadata, created_at, updated_at, user_id)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetConversation :one
SELECT * FROM conversations
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListConversations :many
SELECT * FROM conversations
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: UpdateConversation :one
UPDATE conversations
SET title = $2, model = $3, metadata = $4, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: UpdateConversationTitle :one
UPDATE conversations
SET title = $2, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: UpdateConversationActiveLeaf :one
UPDATE conversations
SET active_leaf_id = $2, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteConversation :exec
UPDATE conversations
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: RestoreConversation :exec
UPDATE conversations
SET deleted_at = NULL, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: CountConversations :one
SELECT COUNT(*) FROM conversations
WHERE deleted_at IS NULL;

-- name: ListConversationsByUser :many
SELECT * FROM conversations
WHERE user_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetConversationByUser :one
SELECT * FROM conversations
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: CountConversationsByUser :one
SELECT COUNT(*) FROM conversations
WHERE user_id = $1 AND deleted_at IS NULL;
