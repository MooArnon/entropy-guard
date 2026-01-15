package binance

import (
	"fmt"
	"github.com/gorilla/websocket"

	"log/slog"
	"entropy-guard/internal/core/model"
)

// ListenKey
const wsURL = "wss://fstream.binance.com/ws/..."

type Streamer struct {
	ApiKey string
	Logger *slog.Logger
}

func (s *Streamer) NewStreamer(ApiKey string, Logger *slog.Logger) *Streamer{
	return &Streamer {
		ApiKey: ApiKey,
		Logger: Logger,
	}
}

func (s* Streamer) Start() <- chan model.PositionInfo {
	// Create the streaming pipeline 
	out := chan(make model.PositionInfo, 100)

	go func() {
		defer close(out)

		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			Logger.Info(fmt.Sprint("Failed connecting to websocket: ", err))
			return
		}

		defer conn.Close()

		logger.Info("Websocket connected")

	}
}