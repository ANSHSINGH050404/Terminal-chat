# Terminal Chat

A seamless and responsive real-time chat application that runs entirely in the terminal. Built with Go, it utilizes goroutines for concurrency and the `gorilla/websocket` library for persistent, low-latency communication.

## Features

- **Real-Time Messaging:** Instant messaging between users over WebSockets.
- **Concurrency:** Fully utilizes Go's goroutines to effectively handle multiple clients and broadcast messages concurrently without blocking.
- **Unified Binary:** Run both the server and client using the same executable simply by providing a different `-mode` flag.
- **User-Friendly CLI Interface:** Clean input prompts that update asynchronously using VT100 terminal escapes to prevent other users' incoming messages from interrupting your active typing.
- **Scalable & Extensible Architecture:** Easy-to-understand JSON packet structure allows for rapid and seamless future extensions.

## Installation

Ensure you have [Go installed](https://go.dev/doc/install).

1. Clone or download the repository.
2. Inside the project directory (`d:\go\TerminalChat`), build the binary:

```bash
go build -o chat.exe
```
*(On Linux/macOS, you can use `go build -o chat`)*

## Usage

### 1. Start the Server
First, start the central chat websocket server that will handle connections and relay messages between clients.

```bash
./chat.exe -mode server -addr localhost:8080
```

### 2. Connect a Client
Open a new terminal window or tab, navigate to the same folder, and start a client. Be sure to specify your username!

```bash
./chat.exe -mode client -username Alice -addr localhost:8080
```

You can open as many terminal windows as you want to simulate multiple users:
```bash
./chat.exe -mode client -username Bob -addr localhost:8080
```

### 3. Chatting
Simply type your message and press `Enter` to broadcast it to the global chat room. 
To intentionally disconnect and exit the chat session gracefully, type:
```text
/quit
```

## Future Extensions & Additional Features

Based on the highly extensible foundation, here are some features planned to be added in the future:

- **Private Messaging:** Implementing direct messages between specific connected users.
- **Data Encryption:** Securing messages using End-to-End Encryption (E2EE) headers.
- **Chat Rooms:** Allowing users to switch contexts or `/join` different rooms or channels.
- **Message History Integration:** Wiring up an SQLite or PostgreSQL database to persist conversation history for users that join mid-session.
- **AI Agent Integration:** Hooking up an automated user client powered by a Large Language Model to converse in chat rooms.

## Dependencies

- [github.com/gorilla/websocket](https://github.com/gorilla/websocket)
