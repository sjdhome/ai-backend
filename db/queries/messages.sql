-- name: CreateMessage :one
INSERT INTO messages (id, conversation_id, parent_id, role, content, metadata, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetMessage :one
SELECT * FROM messages
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListMessagesByConversation :many
SELECT * FROM messages
WHERE conversation_id = $1 AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: GetMessageChain :many
WITH RECURSIVE message_chain AS (
    -- Base case: start from the given message
    SELECT m.*, 0 AS depth
    FROM messages m
    WHERE m.id = $1 AND m.deleted_at IS NULL

    UNION ALL

    -- Recursive case: get parent messages
    SELECT m.*, mc.depth + 1
    FROM messages m
    INNER JOIN message_chain mc ON m.id = mc.parent_id
    WHERE m.deleted_at IS NULL
)
SELECT id, conversation_id, parent_id, role, content, metadata, created_at, deleted_at
FROM message_chain
ORDER BY depth DESC;

-- name: ListSiblings :many
SELECT * FROM messages
WHERE conversation_id = $1
  AND parent_id IS NOT DISTINCT FROM $2
  AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: GetChildren :many
SELECT * FROM messages
WHERE parent_id = $1 AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: HasChildren :one
SELECT EXISTS(
    SELECT 1 FROM messages
    WHERE parent_id = $1 AND deleted_at IS NULL
) AS has_children;

-- name: SoftDeleteMessage :exec
UPDATE messages
SET deleted_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: RestoreMessage :exec
UPDATE messages
SET deleted_at = NULL
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: CountMessagesByConversation :one
SELECT COUNT(*) FROM messages
WHERE conversation_id = $1 AND deleted_at IS NULL;
