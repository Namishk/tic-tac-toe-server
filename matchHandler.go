package main

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/heroiclabs/nakama-common/runtime"
)

const (
	EMPTY = 0
	X     = 1
	O     = 2
)

// Message types for client-server communication
const (
	OpCodeMove    = 1
	OpCodeState   = 2
	OpCodeEnd     = 3
	OpCodeRestart = 4
)

// Game status constants
const (
	StatusWaiting = "waiting"
	StatusPlaying = "playing"
	StatusEnded   = "ended"
)

// Move message structure
type MoveMessage struct {
	Position int `json:"position"`
}

// State broadcast message
type StateBroadcast struct {
	Board       [9]int `json:"board"`
	CurrentTurn int    `json:"current_turn"`
	Status      string `json:"status"`
	Result      string `json:"result,omitempty"`
	Winner      string `json:"winner,omitempty"`
}

// End game message
type EndMessage struct {
	Result string `json:"result"`
	Winner string `json:"winner,omitempty"`
}

// Compile-time check to make sure all required functions are implemented.
var _ runtime.Match = &Match{}

type MatchState struct {
	Board       [9]int                 `json:"board"`
	PlayerOrder []runtime.Presence     `json:"player_order"`
	CurrentTurn int                    `json:"current_turn"`
	MoveCount   int                    `json:"move_count"`
	Status      string                 `json:"status"`
	Result      string                 `json:"result"`
	Winner      string                 `json:"winner"`
	Meta        map[string]interface{} `json:"meta"`
}

type Match struct {
}

type MatchLabel struct {
	Open int `json:"open"`
	Fast int `json:"fast"`
}

func NewMatch(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule) (runtime.Match, error) {
	return &Match{}, nil
}

func (m *Match) MatchInit(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, params map[string]interface{}) (interface{}, int, string) {
	state := &MatchState{
		Board:       [9]int{},
		PlayerOrder: make([]runtime.Presence, 0, 2),
		CurrentTurn: 0,
		MoveCount:   0,
		Status:      StatusWaiting,
		Result:      "",
		Winner:      "",
		Meta:        make(map[string]interface{}),
	}

	// Store match mode from params
	if mode, ok := params["mode"].(string); ok {
		state.Meta["mode"] = mode
	}

	// Mark this as an authoritative match
	state.Meta["authoritative"] = true
	logger.Info("AUTHORITATIVE match initialized with params: %v", params)

	label := &MatchLabel{
		Open: 1,
		Fast: 0,
	}
	labelJSON, _ := json.Marshal(label)

	logger.Info("Creating authoritative match with tick rate 10")
	return state, 10, string(labelJSON) // 10 tick rate for responsive gameplay - authoritative by default
}

func (m *Match) MatchJoinAttempt(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, presence runtime.Presence, metadata map[string]string) (interface{}, bool, string) {
	s, ok := state.(*MatchState)
	if !ok {
		return state, false, "invalid match state"
	}

	// Check if match is full
	if len(s.PlayerOrder) >= 2 {
		return state, false, "match is full"
	}

	// Check if match has ended
	if s.Status == StatusEnded {
		return state, false, "match has ended"
	}

	// Allow join
	return state, true, ""
}

func (m *Match) MatchJoin(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, presences []runtime.Presence) interface{} {
	s, ok := state.(*MatchState)
	if !ok {
		return state
	}

	for _, p := range presences {
		// Check if player is already in the match
		found := false
		for _, existing := range s.PlayerOrder {
			if existing.GetUserId() == p.GetUserId() {
				found = true
				break
			}
		}

		if !found && len(s.PlayerOrder) < 2 {
			s.PlayerOrder = append(s.PlayerOrder, p)
			logger.Info("Player joined: %s (total players: %d)", p.GetUserId(), len(s.PlayerOrder))

			// Start the game when we have 2 players
			if len(s.PlayerOrder) == 2 {
				s.Status = StatusPlaying
				logger.Info("Game started with players: %s vs %s", s.PlayerOrder[0].GetUserId(), s.PlayerOrder[1].GetUserId())

				// Update match label to indicate it's no longer open
				label := &MatchLabel{
					Open: 0,
					Fast: 1,
				}
				labelJSON, _ := json.Marshal(label)
				dispatcher.MatchLabelUpdate(string(labelJSON))
			}
		}
	}

	// Broadcast current state to all players
	m.broadcastState(dispatcher, s)

	return s
}

func (m *Match) MatchLeave(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, presences []runtime.Presence) interface{} {
	s, ok := state.(*MatchState)
	if !ok {
		return state
	}

	for _, p := range presences {
		// Remove the leaving player from PlayerOrder
		for i, existing := range s.PlayerOrder {
			if existing.GetUserId() == p.GetUserId() {
				s.PlayerOrder = append(s.PlayerOrder[:i], s.PlayerOrder[i+1:]...)
				logger.Info("Player left: %s", p.GetUserId())
				break
			}
		}
	}

	// If we have less than 2 players and game is active, end the match
	if len(s.PlayerOrder) < 2 && s.Status == StatusPlaying {
		s.Status = StatusEnded
		s.Result = "abandoned"

		// Determine winner (remaining player)
		if len(s.PlayerOrder) == 1 {
			s.Winner = s.PlayerOrder[0].GetUserId()
		}

		m.broadcastEnd(dispatcher, s)
		logger.Info("Match ended due to player leaving")
	}

	return s
}

func (m *Match) MatchLoop(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, messages []runtime.MatchData) interface{} {
	s, ok := state.(*MatchState)
	if !ok {
		return state
	}

	// Process all incoming messages
	for _, message := range messages {
		switch message.GetOpCode() {
		case OpCodeMove:
			s = m.handleMove(ctx, logger, db, dispatcher, nk, s, message)
		case OpCodeRestart:
			s = m.handleRestart(logger, dispatcher, s, message)
		default:
			logger.Warn("Unknown message opcode: %d", message.GetOpCode())
		}
	}

	return s
}

func (m *Match) MatchSignal(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, data string) (interface{}, string) {
	return nil, ""
}

func (m *Match) MatchTerminate(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, graceSeconds int) interface{} {
	logger.Info("Match terminating")
	return state
}

// Helper method to broadcast current game state to all players
func (m *Match) broadcastState(dispatcher runtime.MatchDispatcher, state *MatchState) {
	message := &StateBroadcast{
		Board:       state.Board,
		CurrentTurn: state.CurrentTurn,
		Status:      state.Status,
		Result:      state.Result,
		Winner:      state.Winner,
	}

	data, err := json.Marshal(message)
	if err != nil {
		return
	}

	dispatcher.BroadcastMessage(OpCodeState, data, state.PlayerOrder, nil, true)
}

// Helper method to broadcast game end
func (m *Match) broadcastEnd(dispatcher runtime.MatchDispatcher, state *MatchState) {
	message := &EndMessage{
		Result: state.Result,
		Winner: state.Winner,
	}

	data, err := json.Marshal(message)
	if err != nil {
		return
	}

	dispatcher.BroadcastMessage(OpCodeEnd, data, state.PlayerOrder, nil, true)
}

// Handle move messages from players
func (m *Match) handleMove(ctx context.Context, logger runtime.Logger, db *sql.DB, dispatcher runtime.MatchDispatcher, nk runtime.NakamaModule, state *MatchState, message runtime.MatchData) *MatchState {
	// Check if game is active
	if state.Status != StatusPlaying {
		logger.Warn("Move attempted in non-playing game state: %s", state.Status)
		return state
	}

	// Check if we have enough players
	if len(state.PlayerOrder) != 2 {
		logger.Warn("Move attempted with insufficient players: %d", len(state.PlayerOrder))
		return state
	}

	// Validate it's the correct player's turn
	currentPlayer := state.PlayerOrder[state.CurrentTurn]
	if currentPlayer.GetUserId() != message.GetUserId() {
		logger.Warn("Move attempted by wrong player. Expected: %s, Got: %s", currentPlayer.GetUserId(), message.GetUserId())
		return state
	}

	// Parse move message
	var moveMsg MoveMessage
	if err := json.Unmarshal(message.GetData(), &moveMsg); err != nil {
		logger.Error("Failed to unmarshal move message: %v", err)
		return state
	}

	// Validate move position
	if moveMsg.Position < 0 || moveMsg.Position > 8 {
		logger.Warn("Invalid move position: %d", moveMsg.Position)
		return state
	}

	// Check if position is already occupied
	if state.Board[moveMsg.Position] != EMPTY {
		logger.Warn("Move attempted on occupied position: %d", moveMsg.Position)
		return state
	}

	// Make the move
	playerPiece := X
	if state.CurrentTurn == 1 {
		playerPiece = O
	}

	state.Board[moveMsg.Position] = playerPiece
	state.MoveCount++

	logger.Info("Player %s made move at position %d", message.GetUserId(), moveMsg.Position)

	// Check for win condition
	if winner := m.checkWinner(state.Board); winner != EMPTY {
		state.Status = StatusEnded
		state.Winner = currentPlayer.GetUserId() // Winner is the player who just made the winning move
		if winner == X {
			state.Result = "X wins"
		} else {
			state.Result = "O wins"
		}
		logger.Info("🎉 Game ended: %s (Winner: %s)", state.Result, state.Winner)

		// Record game statistics for leaderboard
		for _, player := range state.PlayerOrder {
			score := 0
			if player.GetUserId() == state.Winner {
				score = 2
			}
			lb, err := nk.LeaderboardRecordWrite(ctx, "ttt", player.GetUserId(), player.GetUsername(), int64(score), 0, nil, nil)
			if err != nil {
				logger.Error(err.Error())
			}
			logger.Info(lb.OwnerId, lb.LeaderboardId, lb.Rank)
		}
		m.broadcastEnd(dispatcher, state)
	} else if state.MoveCount >= 9 {
		// Check for draw - no winner
		state.Status = StatusEnded
		state.Result = "draw"
		state.Winner = "" // No winner in a draw
		logger.Info("🤝 Game ended in draw")

		// Record game statistics for leaderboard
		for _, player := range state.PlayerOrder {
			score := 1
			nk.LeaderboardRecordWrite(ctx, "ttt", player.GetUserId(), player.GetUsername(), int64(score), 0, nil, nil)
			lb, err := nk.LeaderboardRecordWrite(ctx, "ttt", player.GetUserId(), player.GetUsername(), int64(score), 0, nil, nil)
			if err != nil {
				logger.Error(err.Error())
			}
			logger.Info(lb.OwnerId, lb.LeaderboardId, lb.Rank)
		}
		m.broadcastEnd(dispatcher, state)
	} else {
		// Switch turns
		state.CurrentTurn = (state.CurrentTurn + 1) % 2
	}

	// Broadcast updated state
	m.broadcastState(dispatcher, state)

	return state
}

// Handle restart requests
func (m *Match) handleRestart(logger runtime.Logger, dispatcher runtime.MatchDispatcher, state *MatchState, message runtime.MatchData) *MatchState {
	// Only allow restart if game has ended
	if state.Status != StatusEnded {
		logger.Warn("Restart attempted in non-ended game")
		return state
	}

	p0 := state.PlayerOrder[1]
	p1 := state.PlayerOrder[0]
	// Reset game state
	state.Board = [9]int{}
	state.CurrentTurn = 0
	state.MoveCount = 0
	state.Status = StatusPlaying
	state.Result = ""
	state.Winner = ""
	state.PlayerOrder = []runtime.Presence{p0, p1}

	logger.Info("Game restarted by player %s", message.GetUserId())

	// Broadcast new state
	m.broadcastState(dispatcher, state)

	return state
}

// Check for winning condition
func (m *Match) checkWinner(board [9]int) int {
	// Check rows
	for i := 0; i < 3; i++ {
		if board[i*3] != EMPTY && board[i*3] == board[i*3+1] && board[i*3+1] == board[i*3+2] {
			return board[i*3]
		}
	}

	// Check columns
	for i := 0; i < 3; i++ {
		if board[i] != EMPTY && board[i] == board[i+3] && board[i+3] == board[i+6] {
			return board[i]
		}
	}

	// Check diagonals
	if board[0] != EMPTY && board[0] == board[4] && board[4] == board[8] {
		return board[0]
	}
	if board[2] != EMPTY && board[2] == board[4] && board[4] == board[6] {
		return board[2]
	}

	return EMPTY
}
