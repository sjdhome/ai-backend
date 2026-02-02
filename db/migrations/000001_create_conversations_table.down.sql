-- Drop conversations table and related objects
DROP INDEX IF EXISTS idx_conversations_metadata;
DROP INDEX IF EXISTS idx_conversations_deleted_at;
DROP INDEX IF EXISTS idx_conversations_created_at;
DROP TABLE IF EXISTS conversations;
DROP TYPE IF EXISTS message_role;
