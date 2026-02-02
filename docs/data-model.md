# Data Model Design

This document describes the core data structures for the AI conversation system.

## Overview

The system uses two primary entities:

- **Conversation**: Represents a chat session with metadata
- **Message**: Represents individual messages within a conversation

## Branching Design

The message system supports **branching** (like Git commits or ChatGPT's conversation tree) using a parent-child chain structure.

### How It Works

1. Each Message has a `ParentID` pointing to its previous message
2. The root message (e.g., system prompt) has `ParentID = nil`
3. When a user edits a message, a new Message is created with the same `ParentID` as the edited message
4. This creates siblings under the same parent, forming a branch

### Visual Example

```
[System Message] (root, parentID=nil)
       │
    [User 1]
       │
    [Asst 1]
       │
    [User 2] ─────────────┐
       │                  │
    [Asst 2]         [User 2-v2] (branch: edited User 2)
       │                  │
    [User 3]         [Asst 2-v2]
```

### Why This Design

- **Simplicity**: Single `ParentID` field handles both linear flow and branching
- **Flexibility**: No limit on branch depth or number of branches
- **Traceability**: Easy to reconstruct any conversation path by traversing parents
- **Storage Efficiency**: No data duplication; branches share common ancestors

## Data Structures

### Conversation

| Field | Type | Description |
|-------|------|-------------|
| ID | UUIDv7 | Unique identifier, time-sortable |
| Title | string | Display title for the conversation |
| Model | string | AI model used (e.g., "gpt-4", "claude-3") |
| Metadata | ConversationMetadata | Strongly-typed metadata struct |
| CreatedAt | time.Time | Creation timestamp |
| UpdatedAt | time.Time | Last update timestamp |
| DeletedAt | *time.Time | Soft delete timestamp (nil if not deleted) |
| ActiveLeafID | *UUIDv7 | Current branch's leaf message ID |

**ActiveLeafID Purpose**: When a user switches between branches, this field remembers which branch they were viewing. The UI can use this to restore the correct conversation path.

### Message

| Field | Type | Description |
|-------|------|-------------|
| ID | UUIDv7 | Unique identifier, time-sortable |
| ConversationID | UUIDv7 | Foreign key to Conversation |
| ParentID | *UUIDv7 | Parent message ID (nil for root) |
| Role | Role | One of: "system", "user", "assistant" |
| Content | string | Message text content |
| Metadata | MessageMetadata | Strongly-typed metadata struct |
| CreatedAt | time.Time | Creation timestamp |
| DeletedAt | *time.Time | Soft delete timestamp (nil if not deleted) |

### UUIDv7

All ID fields use **UUIDv7** (RFC 9562). Benefits:

- **Time-sortable**: Contains Unix timestamp, natural chronological ordering
- **Database-friendly**: Better index locality than UUIDv4, reduces page splits
- **Globally unique**: No coordination needed between distributed systems
- **K-sortable**: IDs generated close in time sort close together

In Go, use `github.com/google/uuid` with `uuid.NewV7()`.

### Role Enum

```go
type Role string

const (
    RoleSystem    Role = "system"
    RoleUser      Role = "user"
    RoleAssistant Role = "assistant"
)
```

## Common Operations

| Operation | Implementation |
|-----------|----------------|
| Start conversation | Create Conversation + root Message with `ParentID = nil` |
| Append message | Create Message with `ParentID` = current leaf's ID |
| Edit & branch | Create Message with `ParentID` = edited message's `ParentID` |
| Get current thread | Traverse from `ActiveLeafID` upward via `ParentID` chain |
| Switch branch | Update `Conversation.ActiveLeafID` to target leaf |
| List siblings | Query Messages where `ParentID` equals target's `ParentID` |
| Soft delete | Set `DeletedAt` to current timestamp |

## Metadata Types

Both Conversation and Message have strongly-typed Metadata fields with dedicated struct types. This provides type safety and IDE support while remaining extensible.

### ConversationMetadata

```go
type ConversationMetadata struct {
    // Fields to be added as needed
}
```

### MessageMetadata

```go
type MessageMetadata struct {
    // Fields to be added as needed
}
```

### Why Strongly-Typed

- **Type Safety**: Compile-time checks prevent invalid field access
- **IDE Support**: Autocompletion and documentation
- **Refactoring**: Easy to rename or modify fields across codebase
- **Validation**: Can add struct tags for validation

### Serialization

When storing to database or sending over API, these structs should be serialized to JSON. Use `encoding/json` for marshaling/unmarshaling.

## Soft Delete

Both entities support soft deletion via the `DeletedAt` field:

- `nil` = active record
- Non-nil timestamp = deleted at that time

Queries should filter out records where `DeletedAt IS NOT NULL` unless explicitly including deleted items.
