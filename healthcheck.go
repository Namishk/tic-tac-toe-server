package main

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/heroiclabs/nakama-common/runtime"
)

type HealthCheckResponse struct {
	Success bool `json:"success"`
}

func HealthCheckRpc(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, payload string) (string, error) {
	logger.Info("Health check called with payload: %s", payload)

	response := &HealthCheckResponse{
		Success: true,
	}
	resJson, err := json.Marshal(response)

	if err != nil {
		logger.Error("error json marshal", err)
		return "", runtime.NewError("error marshaling json", INTERNAL)
	}
	return string(resJson), nil
}
