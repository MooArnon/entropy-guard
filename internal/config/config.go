package config

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

const (
	awsRegion     = "ap-southeast-1"
	awsSecretName = "trading-bot"
)

type AwsSecretData struct {
	TRADING_BOT_DB_POSTGRESQL_HOST     string `json:"TRADING_BOT_DB_POSTGRESQL_HOST"`
	TRADING_BOT_DB_POSTGRESQL_PASSWORD string `json:"TRADING_BOT_DB_POSTGRESQL_PASSWORD"`
	BinanceApiKey                      string `json:"BINANCE_API_KEY"`
	BinanceApiSecret                   string `json:"BINANCE_SECRET_KEY"`
	OPENAI_API_KEY                     string `json:"OPENAI_API_KEY"`
}

type AppConfig struct {
	MarketConfig MarketConfig
	AWSConfig    AWSConfig
}

type MarketConfig struct {
	BinanceAPIKey       string
	BinanceAPISecretKey string
}

type AWSConfig struct {
	BinanceRateLimitMetricName string
}

func SetUpConfig() *AppConfig {
	conf := &AppConfig{
		MarketConfig: MarketConfig{
			BinanceAPIKey:       getAwsSecret("BINANCE_API_KEY", awsSecretName, "").BinanceApiKey,
			BinanceAPISecretKey: getAwsSecret("BINANCE_API_SECRET_KEY", awsSecretName, "").BinanceApiSecret,
		},
		AWSConfig: AWSConfig{
			BinanceRateLimitMetricName: getEnv("BINANCE_RATE_LIMIT_METRIC_NAME", ""),
		},
	}
	return conf
}

// Find the string env
func getEnv(name string, fallback string) string {
	env, found := os.LookupEnv(name)
	if found == true {
		return env
	}
	return fallback
}

func getAwsSecret(name string, secretName string, fallback string) AwsSecretData {
	config, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(awsRegion))
	if err != nil {
		fmt.Println("Error at AwsSecret fetching: ", err)
	}

	svc := secretsmanager.NewFromConfig(config)
	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretName),
	}

	result, err := svc.GetSecretValue(context.TODO(), input)
	if err != nil {
		fmt.Println("Error at AwsSecret fetching: ", err)
	}

	var secretData AwsSecretData
	if result.SecretString != nil {
		err = json.Unmarshal([]byte(*result.SecretString), &secretData)
		if err != nil {
			log.Fatalf("Failed to unmarshal secret JSON: %v", err)
		}
	}

	return secretData
}
