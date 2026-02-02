-- Drop foreign key constraint from conversations
ALTER TABLE conversations DROP CONSTRAINT IF EXISTS fk_conversations_active_leaf;

-- Drop messages table and related objects
DROP INDEX IF EXISTS idx_messages_metadata;
DROP INDEX IF EXISTS idx_messages_deleted_at;
DROP INDEX IF EXISTS idx_messages_created_at;
DROP INDEX IF EXISTS idx_messages_parent_id;
DROP INDEX IF EXISTS idx_messages_conversation_id;
DROP TABLE IF EXISTS messages;
