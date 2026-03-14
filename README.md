# mini-grpc

A minimal RPC framework built from scratch in Go — no frameworks, no protobuf, just raw TCP and a custom binary protocol.


---

## What is RPC?

RPC (Remote Procedure Call) lets you call functions on a remote server as if they were local:

```go
// feels like this
result := calculator.Add(5, 3)

// but actually does this over the network
client.Call("Calculator", "Add", payload) // → runs on another machine → returns 8
```

The difference between RPC and HTTP? HTTP is designed for documents. RPC is designed for function calls.

---

## What makes this interesting

Most tutorials implement sequential RPC — send a request, wait, get a response, repeat.

This implementation supports **multiplexing** — multiple requests in flight simultaneously on a single TCP connection, responses matched back to callers by request ID.

```
goroutine 1 → request ID=1 ──┐
goroutine 2 → request ID=2  ─┼──→ server
goroutine 3 → request ID=3 ──┘
                               ┌── response ID=2 → goroutine 2 wakes up
                               ├── response ID=1 → goroutine 1 wakes up
                               └── response ID=3 → goroutine 3 wakes up
```

This is the same mechanism real gRPC uses (via HTTP/2 stream IDs).

---

## Architecture

```
┌─────────────────────────────────────────┐
│           cmd/server & cmd/client        │  ← your application
├─────────────────────────────────────────┤
│              internal/rpc               │  ← Call(), Handle(), Registry
├─────────────────────────────────────────┤
│           internal/protocol             │  ← binary Request/Response encoding
├─────────────────────────────────────────┤
│           internal/transport            │  ← raw TCP + length-prefix framing
└─────────────────────────────────────────┘
```

Each layer only knows about the layer below it.

---

## Binary Protocol

Every message is structured bytes — no JSON, no text parsing.

**Request:**

```
[4 bytes: request ID][1 byte: service len][1 byte: method len][4 bytes: payload len][service][method][payload]
```

**Response:**

```
[4 bytes: request ID][1 byte: status][4 bytes: payload len][payload]
```

Status codes:

```
0x00 = OK
0x01 = ERROR
```

**Why binary?**

- Faster to parse — fixed positions, no string scanning
- Smaller on the wire — no verbose field names
- Unambiguous — no delimiter edge cases

---

## Framing

TCP is a stream — it doesn't know about message boundaries. Without framing, you can't tell where one message ends and the next begins.

Solution: length-prefix framing. Every message is prefixed with its length:

```
[4 bytes: length][N bytes: message]
```

The receiver reads 4 bytes first, learns the message size, then reads exactly that many bytes using `io.ReadFull` — which handles partial reads automatically.

---

## Project Structure

```
mini-grpc/
  cmd/
    server/main.go      ← registers Calculator service, starts server
    client/main.go      ← calls Add and Multiply remotely
  internal/
    protocol/
      message.go        ← Request/Response structs, Encode/Decode
      message_test.go   ← round-trip tests
    transport/
      framing.go        ← WriteFrame/ReadFrame with length prefix
      tcp_server.go     ← TCP listener, goroutine per connection
      tcp_client.go     ← TCP dialer, Send/Receive
    rpc/
      registry.go       ← method registry (service.method → handler)
      server.go         ← reads requests, routes to handlers, sends responses
      client.go         ← Call() with multiplexing via pending channels
```

---

## Getting Started

```bash
git clone https://github.com/Mamsheikh/mini-grpc
cd mini-grpc
go mod tidy
```

**Terminal 1 — start the server:**

```bash
go run cmd/server/main.go
```

**Terminal 2 — run the client:**

```bash
go run cmd/client/main.go
```

Expected output:

```
Add(5, 3) = 8
Multiply(14, 14) = 196
```

---

## How Multiplexing Works

Each in-flight request gets its own channel:

```go
// Call() creates a channel and stores it
ch := make(chan *protocol.Response, 1)
pending[id] = ch

// sends request and blocks waiting
resp := <-ch

// reader goroutine routes response to correct channel
pending[resp.RequestID] <- resp
```

Multiple goroutines can call `Call()` simultaneously — each sleeps on its own channel until its response arrives.

---

## Registering Your Own Services

```go
registry := rpc.NewRegistry()

registry.Register("MyService", "MyMethod", func(payload []byte) ([]byte, error) {
    // decode payload
    // do work
    // return result as bytes
})

server := rpc.NewServer(registry)
tcpServer := transport.NewTCPServer(":8080", server.Handle)
tcpServer.Start()
```
