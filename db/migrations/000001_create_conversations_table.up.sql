-- Create message_role enum type
CREATE TYPE message_role AS ENUM ('system', 'user', 'assistant');

-- Create conversations table
CREATE TABLE conversations (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    active_leaf_id UUID
);

-- Create indexes
CREATE INDEX idx_conversations_created_at ON conversations(created_at DESC);
CREATE INDEX idx_conversations_deleted_at ON conversations(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_conversations_metadata ON conversations USING GIN (metadata);
