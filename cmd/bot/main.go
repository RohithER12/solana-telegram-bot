package main

import (
	"log"
	"solanatelegrmbot/config"
	"solanatelegrmbot/internal/bot"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {

	cfg := config.Load()

	// Telegram
	tg, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		log.Fatal(err)
	}
	tg.Debug = false

	// Solana
	client := sol.NewClient(cfg.RPCURL)
	if err := client.Ping(tg.Context()); err != nil {
		log.Fatal("Solana RPC unreachable: ", err)
	}

	// Wallets: choose one loaderß
	ws, err := sol.LoadWalletsFromEnv()
	if err != nil {
		// fallback to keystore
		ws, err = sol.LoadWalletsFromKeydir(cfg.KeystoreDir)
		if err != nil || len(ws) == 0 {
			log.Fatal("No wallets loaded: ", err)
		}
	}

	svc := &services.WalletService{Client: client, Wallets: ws, Network: cfg.Network}
	h := &bot.Handler{BOT: tg, Svc: svc, AllowedUsers: cfg.AllowedUsers}

	log.Println("Bot is running…")
	// h.Start() // long polling
	select {}
}
