package profit

import (
	"log/slog"
)

type Profit struct {
	logger *slog.Logger
} 

func NewProfit(logger *slog.Logger) *Profit{
	return &Profit{
		logger: logger,
	}
}

func (p *Profit) ProfitTrailing(TPReductionPercentage float64) {
	p.logger.Info("============ Trailing... ============")
	
}
