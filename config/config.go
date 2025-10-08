package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	BotToken     string
	RPCURL       string
	Network      string
	AllowedUsers map[int64]bool
	KeystoreDir  string
}

func Load() *Config {
	_ = godotenv.Load()

	c := &Config{
		BotToken:     os.Getenv("BOT_TOKEN"),
		RPCURL:       os.Getenv("SOLANA_RPC_URL"),
		Network:      os.Getenv("NETWORK"),
		KeystoreDir:  os.Getenv("KEYSTORE_DIR"),
		AllowedUsers: map[int64]bool{},
	}
	if c.BotToken == "" || c.RPCURL == "" {
		log.Fatal("BOT_TOKEN and SOLANA_RPC_URL are required")
	}
	ids := strings.Split(os.Getenv("ALLOWED_TELEGRAM_USER_IDS"), ",")
	for _, raw := range ids {
		if raw == "" {
			continue
		}
		var id int64
		_, _ = fmt.Sscan(strings.TrimSpace(raw), &id)
		if id != 0 {
			c.AllowedUsers[id] = true
		}
	}
	return c
}
