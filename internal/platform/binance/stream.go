package binance

import (
	"fmt"
	"time"

	"github.com/gorilla/websocket"

	"entropy-guard/internal/core/model"
	"log/slog"
)

// ListenKey
const wsURL = "wss://fstream.binance.com/ws/..."

type Streamer struct {
	apiKey string
	Logger *slog.Logger
}

func NewStreamer(apiKey string, Logger *slog.Logger) *Streamer {
	return &Streamer{
		apiKey: apiKey,
		Logger: Logger,
	}
}

func (s *Streamer) Start() <-chan model.PositionInfo {
	// Create the streaming pipeline
	out := make(chan model.PositionInfo, 100)

	listenKey, err := s.CreateListenKey()
	if err != nil {
		s.Logger.Info(fmt.Sprintln("Error at generate listen key: ", listenKey))
	}

	go func() {
		defer close(out)

		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			s.Logger.Info(fmt.Sprint("Failed connecting to websocket: ", err))
			return
		}
		defer conn.Close()
		s.Logger.Info("Websocket connected")

		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				s.Logger.Info(fmt.Sprintln("Error at stream: ", err))
				time.Sleep(1 * time.Second)
				continue
			}

			s.Logger.Info(fmt.Sprint("message: ", message))

		}
	}()

	go func() {
		// ตั้งเวลาปลุกทุก 30 นาที (Binance หมดอายุ 60 นาที)
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				// ถึงเวลา! สั่ง Refresh
				err := s.KeepAliveListenKey(listenKey)
				if err != nil {
					s.Logger.Error("🔥 Refresh ListenKey Failed", "error", err)
					// ถ้า Refresh ไม่ผ่านหลายรอบ อาจต้องสั่ง Reconnect WebSocket ใหม่
				}

				// กรณีมี channel สำหรับสั่งปิด (Graceful Shutdown)
				// case <-stopChan:
				//    return
			}
		}
	}()
	return out
}
