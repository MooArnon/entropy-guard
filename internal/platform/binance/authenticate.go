package binance

import (
	"fmt"
)

type Authenticator struct {
	BinanceApiKey       string
	BinanceApiSecretKey string
}

func NewAuthenticator(BinanceApiKey string, BinanceApiSecretKey string) *Authenticator {
	return &Authenticator{
		BinanceApiKey:       BinanceApiKey,
		BinanceApiSecretKey: BinanceApiSecretKey,
	}
}

func (a *Authenticator) GetRefreshToken() string {
	fmt.Print("Hello world")
	return ""
}
