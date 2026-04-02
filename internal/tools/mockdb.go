package tools

import (
	"time"
)

type mockDB struct{}

var mockLoginDetails = map[string]LoginDetails{
	"alex": {
		Username:  "alex",
		AuthToken: "mockToken123",
	},
	"john": {
		Username:  "john",
		AuthToken: "mockToken456",
	},
	"jane": {
		Username:  "jane",
		AuthToken: "mockToken789",
	},
	"doe": {
		Username:  "doe",
		AuthToken: "mockToken000",
	},
}

var mockCoinDetails = map[string]CoinDetails{
	"alex": {
		Username: "alex",
		Coins:    1000,
	},
	"john": {
		Username: "john",
		Coins:    500,
	},
	"jane": {
		Username: "jane",
		Coins:    200,
	},
	"doe": {
		Username: "doe",
		Coins:    0,
	},
}

func (db *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	// Simulate database call
	time.Sleep(100 * time.Millisecond)
	var clientData = LoginDetails{}
	clientData, ok := mockLoginDetails[username]
	if !ok {
		return nil
	}
	return &clientData
}

func (db *mockDB) GetUserCoins(username string) *CoinDetails {
	// Simulate database call
	time.Sleep(100 * time.Millisecond)
	var coinData, ok = mockCoinDetails[username]
	if !ok {
		return nil
	}
	return &coinData
}

func (db *mockDB) SetupDatabase() error {
	// Simulate database setup
	time.Sleep(200 * time.Millisecond)
	return nil
}
