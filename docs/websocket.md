# WebSocket Protocol Documentation

This document describes the WebSocket protocol for real-time AI chat interactions.

## Overview

The WebSocket API enables real-time, server-to-client communication for:
- Streaming AI responses (incremental content delivery)
- Notifying clients about message truncation (when editing creates a new branch)

**Note:** Sending messages and editing messages are done via REST API. WebSocket is primarily for receiving server-pushed updates.

## Connection

### Endpoint

```
GET /api/ws
```

### Authentication

Authentication can be provided in two ways:

1. **Authorization Header** (Recommended for clients that support custom headers):
   ```
   Authorization: Bearer <access_token>
   ```

2. **Query Parameter** (For clients that cannot set custom headers):
   ```
   /api/ws?token=<access_token>
   ```

### Connection Success

Upon successful connection, the server sends a `connect` message:

```json
{
  "type": "connect",
  "payload": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "john_doe"
  }
}
```

## Message Format

All messages follow this structure:

```json
{
  "type": "<message_type>",
  "request_id": "<optional_correlation_id>",
  "payload": { ... }
}
```

| Field | Type | Description |
|-------|------|-------------|
| type | string | Message type identifier |
| request_id | string | Optional ID for correlation |
| payload | object | Message-specific data |

## Message Types

### Server to Client

| Type | Description |
|------|-------------|
| `connect` | Connection established |
| `pong` | Response to ping |
| `error` | Error occurred |
| `stream_start` | AI response streaming started |
| `stream_delta` | Incremental AI response content |
| `stream_end` | AI response streaming completed |
| `truncate` | Notify client to remove messages from a point |

### Client to Server

| Type | Description |
|------|-------------|
| `ping` | Heartbeat request |

## Message Details

### Ping / Pong

Client sends ping to verify connection is alive:

```json
{
  "type": "ping",
  "request_id": "123"
}
```

Server responds with pong:

```json
{
  "type": "pong",
  "request_id": "123"
}
```

### Error

Server sends error when something goes wrong:

```json
{
  "type": "error",
  "request_id": "123",
  "payload": {
    "code": "invalid_message",
    "message": "invalid message format"
  }
}
```

#### Error Codes

| Code | Description |
|------|-------------|
| `invalid_message` | Message format is invalid |
| `unknown_type` | Unknown message type |

### Stream Start

Server notifies that AI response streaming has started:

```json
{
  "type": "stream_start",
  "request_id": "msg_001",
  "payload": {
    "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
    "message_id": "770e8400-e29b-41d4-a716-446655440002",
    "parent_id": "660e8400-e29b-41d4-a716-446655440001"
  }
}
```

### Stream Delta

Server sends incremental content as it's generated:

```json
{
  "type": "stream_delta",
  "request_id": "msg_001",
  "payload": {
    "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
    "message_id": "770e8400-e29b-41d4-a716-446655440002",
    "delta": "I'm doing"
  }
}
```

### Stream End

Server notifies that streaming is complete:

```json
{
  "type": "stream_end",
  "request_id": "msg_001",
  "payload": {
    "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
    "message_id": "770e8400-e29b-41d4-a716-446655440002",
    "full_content": "I'm doing well, thank you for asking! How can I help you today?"
  }
}
```

### Truncate

Server notifies client to remove messages starting from a specific message. This is used when a user edits a message, creating a new branch:

```json
{
  "type": "truncate",
  "payload": {
    "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
    "from_message_id": "660e8400-e29b-41d4-a716-446655440001"
  }
}
```

When receiving this message, the client should:
1. Remove the message with `from_message_id` from the UI
2. Remove all descendant messages of that message

## Typical Flow

```
Client                                  Server
  |                                        |
  |  -------- WebSocket Connect -------->  |
  |                                        |
  |  <------- connect ------------------   |
  |                                        |
  |  -- POST /api/.../messages (REST) -->  |
  |  <-- 201 Created (user message) -----  |
  |                                        |
  |  <------- stream_start -------------   |
  |  <------- stream_delta -------------   |
  |  <------- stream_delta -------------   |
  |  <------- stream_end ---------------   |
  |                                        |
  |  -- POST /.../edit (REST, edit) ---->  |
  |  <-- 201 Created (new branch) -------  |
  |  <------- truncate -----------------   |
  |                                        |
  |  <------- stream_start -------------   |
  |  <------- stream_delta -------------   |
  |  <------- stream_end ---------------   |
  |                                        |
```

## Connection Lifecycle

### Heartbeat

The server sends WebSocket ping frames every 30 seconds. If the client doesn't respond with a pong within 60 seconds, the connection is closed.

Clients can also send application-level `ping` messages and expect `pong` responses.

### Reconnection

Clients should implement automatic reconnection with exponential backoff:

1. On disconnect, wait 1 second
2. Attempt to reconnect
3. If failed, double the wait time (max 30 seconds)
4. Repeat until connected

## Configuration

| Parameter | Default | Description |
|-----------|---------|-------------|
| Ping Interval | 30s | Server ping frequency |
| Pong Timeout | 60s | Maximum wait for pong |
| Write Timeout | 10s | Message write timeout |
| Max Message Size | 512KB | Maximum incoming message size |
