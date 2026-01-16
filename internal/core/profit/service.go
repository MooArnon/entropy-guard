package profit

import (
	"entropy-guard/internal/config"
	"log/slog"

	aws "entropy-guard/internal/platform/binance"
)

type Profit struct {
	apiKey string
	logger *slog.Logger
}

func NewProfit(logger *slog.Logger) *Profit {
	conf := config.SetUpConfig()
	return &Profit{
		apiKey: conf.MarketConfig.BinanceAPIKey,
		logger: logger,
	}
}

func (p *Profit) ProfitTrailing(TPReductionPercentage float64) {
	p.logger.Info("============ Trailing... ============")

	stm := aws.NewStreamer(p.apiKey, p.logger)
	stm.Start()

}
