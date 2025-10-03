# Tic-Tac-Toe Server

A multiplayer tic-tac-toe game server built with [Nakama](https://nakama.io/), an open-source server for social and real-time games.

## Features

- **Real-time Multiplayer**: Players can join matches and play against each other in real-time
- **Match-based System**: Automated matchmaking with support for 2-player games
- **Game State Management**: Complete game state tracking including board positions, player turns, and win conditions
- **WebSocket Communication**: Real-time bidirectional communication between clients and server
- **Docker Support**: Easy deployment using Docker and Docker Compose

## Architecture

This server is built as a Nakama plugin written in Go. It includes:

- **Match Handler** (`matchHandler.go`): Core game logic, board state management, and move validation
- **RPC Handler** (`matchRpc.go`): Remote procedure calls for game operations
- **Health Check** (`healthcheck.go`): Service health monitoring
- **Main Module** (`main.go`): Nakama plugin initialization and registration

## Game Mechanics

- **Board**: 3x3 grid with positions numbered 0-8
- **Players**: X (player 1) and O (player 2)
- **Win Conditions**: Three in a row (horizontal, vertical, or diagonal)
- **Game States**: Waiting for players → Playing → Ended

### Message Types

- `OpCodeMove (1)`: Player move submission
- `OpCodeState (2)`: Game state updates
- `OpCodeEnd (3)`: Game end notification
- `OpCodeRestart (4)`: Game restart request

## Prerequisites

- [Docker](https://docker.com/) and Docker Compose
- [Go 1.25+](https://golang.org/) (for development)

## Quick Start

### Using Docker Compose (Recommended)

1. Clone the repository:

   ```bash
   git clone <repository-url>
   cd tttServer
   ```

2. Start the services:

   ```bash
   docker-compose up -d
   ```

3. The server will be available at:
   - **HTTP API**: `http://localhost:7350`
   - **gRPC API**: `localhost:7349`
   - **WebSocket**: `ws://localhost:7350/ws`
   - **PostgreSQL**: `localhost:5432`

### Development Setup

1. Install dependencies:

   ```bash
   go mod download
   ```

2. Build the plugin:

   ```bash
   go build --trimpath --buildmode=plugin -o ./backend.so
   ```

3. The built plugin (`backend.so`) can be loaded by Nakama server.

## Configuration

The server uses `local.yml` for Nakama configuration. Key settings include:

- Database connection to PostgreSQL
- WebSocket and HTTP endpoint configurations
- Plugin loading settings
- Logging and debug options

## API Usage

### Joining a Match

Clients can join matches through Nakama's matchmaking system. The server will automatically create matches for 2 players.

### Making Moves

Send move commands via WebSocket with the following structure:

```json
{
	"op_code": 1,
	"data": {
		"position": 4
	}
}
```

### Game State Updates

The server broadcasts game state updates to all connected players:

```json
{
	"op_code": 2,
	"data": {
		"board": [0, 1, 0, 2, 1, 0, 0, 0, 0],
		"marks": { "player1": 1, "player2": 2 },
		"turn": "player1",
		"winner": null,
		"status": "playing"
	}
}
```

## Project Structure

```
├── main.go              # Nakama plugin entry point
├── matchHandler.go      # Game logic and match handling
├── matchRpc.go         # RPC endpoints
├── healthcheck.go      # Health monitoring
├── docker-compose.yml  # Docker orchestration
├── dockerfile          # Container build instructions
├── local.yml           # Nakama server configuration
├── go.mod             # Go module dependencies
└── vendor/            # Vendored dependencies
```

## Dependencies

- **Nakama Common**: Runtime and API libraries for Nakama server plugins
- **Protocol Buffers**: For efficient data serialization
- **PostgreSQL**: Database for persistent storage

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is open source. Please check the license file for details.

## Support

For issues and questions:

- Check the [Nakama documentation](https://nakama.io/docs/)
- Review the game logic in `matchHandler.go`
- Examine the Docker setup in `docker-compose.yml`
