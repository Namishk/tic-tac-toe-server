package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/heroiclabs/nakama-common/runtime"
)

type findMatchRequest struct {
	Mode string `json:"mode"`
}

type findMatchResponse struct {
	MatchID string `json:"match_id"`
	Created bool   `json:"created"`
}

func findMatchRPC(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, payload string) (string, error) {
	var req findMatchRequest
	if err := json.Unmarshal([]byte(payload), &req); err != nil {
		return "", fmt.Errorf("invalid payload: %w", err)
	}
	if req.Mode == "" {
		return "", fmt.Errorf("mode required")
	}

	minSize := 1
	maxSize := 1
	query := "+label.open:1"

	matches, err := nk.MatchList(ctx, 10, true, "", &minSize, &maxSize, query)

	if err != nil {
		logger.Error(err.Error())
	} else {
		if len(matches) > 0 {
			match := matches[0]

			resp := findMatchResponse{MatchID: match.GetMatchId(), Created: false}
			out, _ := json.Marshal(resp)
			return string(out), nil
		} else {

			matchParams := map[string]interface{}{
				"mode":          req.Mode,
				"authoritative": true,
			}

			matchID, err := nk.MatchCreate(ctx, "tictactoe", matchParams)
			if err != nil {
				return "", fmt.Errorf("match create failed: %w", err)
			}
			logger.Info("AUTHORITATIVE match created successfully with ID: %s", matchID)
			logger.Info("%v <------------------matches", matches)

			resp := findMatchResponse{MatchID: matchID, Created: true}
			out, _ := json.Marshal(resp)
			return string(out), nil
		}

	}
	return "", runtime.NewError("error finding match", INTERNAL)

}
