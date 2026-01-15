package binance

import (
	""
)

type Authenticator struct {
	BinanceApiKey 		string
	BinanceApiSecretKey string
}


func (a *Authenticator) NewAuthenticator(BinanceApiKey string, BinanceApiSecretKey string) *Authenticator {
	return &Authenticator{
		BinanceApiKey: BinanceApiKey
		BinanceApiSecretKey: BinanceApiSecretKey
	}
}

func (a *Authenticator) GetRefreshToken() string {
	
}