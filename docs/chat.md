# Chat API Documentation

This document describes the REST API endpoints for the AI chat system.

## Overview

The Chat API provides endpoints for managing conversations and messages with AI models. All endpoints require authentication via Bearer token.

## Base URL

All endpoints are prefixed with `/api`.

## Authentication

Include the access token in the `Authorization` header:

```
Authorization: Bearer <access_token>
```

## API Versioning

Optionally specify the API version using the `X-API-Version` header. If not specified, the latest version is used.

```
X-API-Version: 1
```

The response will include the actual version used in the same header.

## Endpoints

### Models

#### List Models

Returns the list of available AI models.

```
GET /api/models
```

**Response**

```json
[
  {
    "id": "gpt-4o",
    "name": "GPT-4o",
    "provider": "openai"
  },
  {
    "id": "gpt-4o-mini",
    "name": "GPT-4o Mini",
    "provider": "openai"
  },
  {
    "id": "claude-3-5-sonnet",
    "name": "Claude 3.5 Sonnet",
    "provider": "anthropic"
  },
  {
    "id": "claude-3-5-haiku",
    "name": "Claude 3.5 Haiku",
    "provider": "anthropic"
  }
]
```

### Conversations

#### Create Conversation

Creates a new conversation.

```
POST /api/conversations
```

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| title | string | No | Conversation title (default: "New Conversation") |
| model | string | No | AI model ID (default: "gpt-4o") |

**Example Request**

```json
{
  "title": "My Chat",
  "model": "gpt-4o"
}
```

**Response (201 Created)**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "My Chat",
  "model": "gpt-4o",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### List Conversations

Lists conversations for the authenticated user with pagination.

```
GET /api/conversations
```

**Query Parameters**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| page | integer | 1 | Page number |
| page_size | integer | 20 | Items per page (max 100) |

**Response (200 OK)**

```json
{
  "conversations": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "My Chat",
      "model": "gpt-4o",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z",
      "active_leaf_id": "660e8400-e29b-41d4-a716-446655440001"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20
}
```

#### Get Conversation

Gets a single conversation by ID.

```
GET /api/conversations/:id
```

**Response (200 OK)**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "My Chat",
  "model": "gpt-4o",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z",
  "active_leaf_id": "660e8400-e29b-41d4-a716-446655440001"
}
```

#### Update Conversation

Updates a conversation's title and/or model.

```
PATCH /api/conversations/:id
```

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| title | string | No | New conversation title |
| model | string | No | New AI model ID |

**Example Request**

```json
{
  "title": "Updated Title",
  "model": "claude-3-5-sonnet"
}
```

**Response (200 OK)**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Updated Title",
  "model": "claude-3-5-sonnet",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z",
  "active_leaf_id": "660e8400-e29b-41d4-a716-446655440001"
}
```

#### Delete Conversation

Soft deletes a conversation.

```
DELETE /api/conversations/:id
```

**Response (200 OK)**

```json
{
  "message": "conversation deleted"
}
```

### Messages

#### Get Messages

Returns the current message path for a conversation. Messages are returned as a flat array representing the currently selected branch path.

```
GET /api/conversations/:id/messages
```

**Response (200 OK)**

```json
{
  "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
  "messages": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "parent_id": null,
      "role": "user",
      "content": "Hello!",
      "created_at": "2024-01-15T10:31:00Z",
      "sibling_count": 1,
      "sibling_index": 0
    },
    {
      "id": "770e8400-e29b-41d4-a716-446655440002",
      "parent_id": "660e8400-e29b-41d4-a716-446655440001",
      "role": "assistant",
      "content": "Hi there! How can I help you?",
      "created_at": "2024-01-15T10:31:05Z",
      "sibling_count": 2,
      "sibling_index": 0
    }
  ]
}
```

**Response Fields**

| Field | Description |
|-------|-------------|
| sibling_count | Total number of sibling messages at this position |
| sibling_index | Index of the current message among its siblings (0-based) |

When `sibling_count > 1`, the message has branches. Use the Switch Branch API to navigate between them.

#### Send Message

Sends a new message in a conversation.

```
POST /api/conversations/:id/messages
```

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| content | string | Yes | Message content |
| parent_id | uuid | No | Parent message ID (for branching) |

**Example Request**

```json
{
  "content": "Hello!",
  "parent_id": "660e8400-e29b-41d4-a716-446655440001"
}
```

**Response (201 Created)**

```json
{
  "id": "880e8400-e29b-41d4-a716-446655440003",
  "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
  "parent_id": "660e8400-e29b-41d4-a716-446655440001",
  "role": "user",
  "content": "Hello!",
  "created_at": "2024-01-15T10:32:00Z"
}
```

#### Edit Message

Edits a message by creating a new branch (sibling message with the same parent).

```
POST /api/conversations/:id/messages/:messageId/edit
```

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| content | string | Yes | New message content |

**Example Request**

```json
{
  "content": "Hello, how are you?"
}
```

**Response (201 Created)**

```json
{
  "id": "990e8400-e29b-41d4-a716-446655440004",
  "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
  "parent_id": "660e8400-e29b-41d4-a716-446655440001",
  "role": "user",
  "content": "Hello, how are you?",
  "created_at": "2024-01-15T10:33:00Z"
}
```

#### Switch Branch

Switches to a different branch in the conversation. Specify a message and the target sibling index to switch to.

```
POST /api/conversations/:id/switch-branch
```

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| message_id | uuid | Yes | A message at the branch point (used to identify the sibling group) |
| sibling_index | integer | Yes | The index of the sibling to switch to (0-based) |

**Example Request**

```json
{
  "message_id": "770e8400-e29b-41d4-a716-446655440002",
  "sibling_index": 1
}
```

**Response (200 OK)**

Returns the updated message path after switching:

```json
{
  "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
  "messages": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "parent_id": null,
      "role": "user",
      "content": "Hello!",
      "created_at": "2024-01-15T10:31:00Z",
      "sibling_count": 1,
      "sibling_index": 0
    },
    {
      "id": "770e8400-e29b-41d4-a716-446655440003",
      "parent_id": "660e8400-e29b-41d4-a716-446655440001",
      "role": "assistant",
      "content": "Hello! Nice to meet you!",
      "created_at": "2024-01-15T10:31:10Z",
      "sibling_count": 2,
      "sibling_index": 1
    }
  ]
}
```

#### Regenerate

Regenerates an assistant message. This creates a new assistant message as a sibling of the original message (same parent), and triggers AI to generate a new response. Only assistant messages can be regenerated.

```
POST /api/conversations/:id/regenerate
```

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| message_id | uuid | Yes | The assistant message to regenerate |

**Example Request**

```json
{
  "message_id": "770e8400-e29b-41d4-a716-446655440002"
}
```

**Response (201 Created)**

Returns the newly created message (content is initially empty, will be streamed via WebSocket):

```json
{
  "id": "880e8400-e29b-41d4-a716-446655440004",
  "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
  "parent_id": "660e8400-e29b-41d4-a716-446655440001",
  "role": "assistant",
  "content": "",
  "created_at": "2024-01-15T10:35:00Z"
}
```

**WebSocket Notifications**

After calling this endpoint, clients connected via WebSocket will receive:
1. `truncate` - Notification to remove the old message path from UI
2. `stream_start` - AI generation started
3. `stream_delta` - Incremental content updates
4. `stream_end` - AI generation complete with full content

**Error Responses**

| Status Code | Description |
|-------------|-------------|
| 400 | Message is not an assistant message |
| 404 | Conversation or message not found |

## Error Responses

All errors follow this format:

```json
{
  "message": "error description"
}
```

### Common Error Codes

| Status Code | Description |
|-------------|-------------|
| 400 | Bad Request - Invalid input |
| 401 | Unauthorized - Missing or invalid token |
| 403 | Forbidden - Insufficient permissions |
| 404 | Not Found - Resource not found |
| 500 | Internal Server Error |

## Message Branching

The chat system supports message branching for editing and exploring alternative conversation paths.

### How Branching Works

1. Each message has a `parent_id` pointing to its parent message (null for first message)
2. Messages with the same `parent_id` are siblings (branches)
3. Editing a message creates a new sibling with the same parent
4. Branch selections are stored per-conversation in metadata

### Branch Selection Behavior

When switching branches:
- Only the selection at the specified parent level changes
- Subsequent messages follow the previously selected branches
- If a subsequent branch selection becomes invalid (the selected message no longer exists in the new path), it falls back to the first sibling

### Example Scenario

```
[User 1] (root)
    │
[Asst 1] ←──────────┐
    │               │
[User 2]       [User 2-v2] (edited)
    │               │
[Asst 2]       [Asst 2-v2]
    │
[User 3]
```

- If user is viewing the left path and switches to `[User 2-v2]`:
  - Path becomes: User 1 → Asst 1 → User 2-v2 → Asst 2-v2
- The selection for "User 3's parent" (Asst 2) is preserved
- If user later switches back to `[User 2]`, they see: User 1 → Asst 1 → User 2 → Asst 2 → User 3
