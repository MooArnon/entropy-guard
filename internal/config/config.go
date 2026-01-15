package config

import (
	"os"
)

func AppConfig struct {
	MarketConfig MarketConfig
	AWSConfig AWSConfig
}

func MarketConfig struct {
	BinanceAPIKey string
	BinanceAPISecretKey string
}

func AWSConfig struct {
	BinanceRateLimitMetricName string
}

func SetUpConfig() &AppConfig {
	return AppConfig {
		MarketConfig: os.
	}
}