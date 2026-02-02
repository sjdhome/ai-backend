-- Remove user_id column from conversations table
DROP INDEX IF EXISTS idx_conversations_user_id;
ALTER TABLE conversations DROP COLUMN IF EXISTS user_id;
