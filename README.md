# own-redis

A simple in-memory key-value database written in Go, inspired by Redis.  
This project uses the UDP protocol for communication and supports basic commands like `PING`, `SET`, and `GET` with optional key expiration via `PX`.

## Features

- ✅ UDP-based key-value store
- ✅ Commands: `PING`, `SET`, `GET`
- ✅ TTL support using `PX <milliseconds>`
- ✅ In-memory storage with `sync.RWMutex` for safe concurrent access
- ✅ Lightweight and dependency-free (only standard library)

## Installation

```bash
git clone https://github.com/your-username/own-redis.git
cd own-redis
go build -o own-redis .
```

## Usage

Start the server:

```bash
./own-redis --port 8080
```

Then use `netcat` (or any UDP client) to interact with the server:

```bash
# In another terminal
echo "PING" | nc -u -w1 127.0.0.1 8080
# Output: PONG

echo "SET foo bar" | nc -u -w1 127.0.0.1 8080
# Output: OK

echo "GET foo" | nc -u -w1 127.0.0.1 8080
# Output: bar
```

### TTL Example

```bash
echo "SET temp value px 3000" | nc -u -w1 127.0.0.1 8080
# OK

# Wait < 3 seconds
echo "GET temp" | nc -u -w1 127.0.0.1 8080
# value

# Wait > 3 seconds
echo "GET temp" | nc -u -w1 127.0.0.1 8080
# (nil)
```

## Available Commands

| Command           | Description                         |
|------------------|-------------------------------------|
| `PING`           | Checks if the server is alive       |
| `SET key value`  | Stores a key with a value           |
| `SET key value px <ms>` | Stores key with expiration in ms |
| `GET key`        | Retrieves a value by key            |

## Project Structure

```
own-redis/
├── go.mod              # Go module definition
├── own-redis           # Compiled binary (after running go build)
├── README.md           # Project documentation
├── main.go             # Entry point: UDP server and CLI flags
└── internal/           # Internal logic (not exported outside)
    ├── store.go        # DB struct and constructor (NewDB)
    ├── methods.go      # Set and Get methods with TTL support
    └── commands.go     # Command parsing and execution (PING, SET, GET, PX)
