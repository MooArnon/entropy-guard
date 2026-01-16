package main

import (
	"flag"
	"os"

	"entropy-guard/internal/config"
	"entropy-guard/internal/core/profit"
	"entropy-guard/pkg/utils"
)

const (
	TPReductionPercentage = 1.0
)

func main() {
	mode := flag.String("mode", "", "Start execution mode, profit_trailing or stoploss")
	flag.Parse()

	conf := config.SetUpConfig()
	logger := utils.GetLogger()

	// TODO DELETE
	logger.Info(conf.AWSConfig.BinanceRateLimitMetricName)
	// TODO DELETE

	switch *mode {
	case "profit_trailing":
		logger.Info("============== Starting service profit_trailing... ==============")
		profit := profit.NewProfit(logger)
		profit.ProfitTrailing(TPReductionPercentage)
	default:
		logger.Info("Please, specify the mode")
		os.Exit(1)
	}
}
