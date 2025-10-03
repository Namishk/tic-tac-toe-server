package main

import (
	"context"
	"database/sql"

	"github.com/heroiclabs/nakama-common/runtime"
)

const (
	OK                  = 0
	CANCELED            = 1
	UNKNOWN             = 2
	INVALID_ARGUMENT    = 3
	DEADLINE_EXCEEDED   = 4
	NOT_FOUND           = 5
	ALREADY_EXISTS      = 6
	PERMISSION_DENIED   = 7
	RESOURCE_EXHAUSTED  = 8
	FAILED_PRECONDITION = 9
	ABORTED             = 10
	OUT_OF_RANGE        = 11
	UNIMPLEMENTED       = 12
	INTERNAL            = 13
	UNAVAILABLE         = 14
	DATA_LOSS           = 15
	UNAUTHENTICATED     = 16
)

func InitModule(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, initializer runtime.Initializer) error {
	// Register RPCs
	initializer.RegisterRpc("healthcheck", HealthCheckRpc)
	initializer.RegisterRpc("findMatch", findMatchRPC)

	// Register match handler
	if err := initializer.RegisterMatch("tictactoe", NewMatch); err != nil {
		logger.Error("Error register match", err)
		return err
	}

	if err := nk.LeaderboardCreate(ctx, "ttt", true, "desc", "incr", "", make(map[string]any), true); err != nil {
		logger.Error("Error creating leaderbord", err)
		return err
	}

	logger.Info("Tic-tac-toe server module initialized successfully")
	return nil
}

// This is a Nakama runtime module, so we don't need a main function
// The Nakama server will load this as a plugin
