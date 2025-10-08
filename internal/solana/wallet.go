package solana

// import (
// 	"encoding/json"
// 	"errors"
// 	"fmt"
// 	"os"
// 	"path/filepath"
// 	"strings"

// 	"github.com/gagliardetto/solana-go"
// )

// type Wallet struct {
// 	Priv solana.PrivateKey
// 	Pub  solana.PublicKey
// 	Tag  string // e.g., "WALLET_1"
// }

// func LoadWalletsFromEnv() ([]Wallet, error) {
// 	ws := []Wallet{}
// 	for i := 1; i <= 20; i++ {
// 		key := fmt.Sprintf("WALLET_%d_PRIVKEY_BASE58", i)
// 		b58 := strings.TrimSpace(os.Getenv(key))
// 		if b58 == "" {
// 			continue
// 		}
// 		priv, err := solana.PrivateKeyFromBase58(b58)
// 		if err != nil {
// 			return nil, err
// 		}
// 		ws = append(ws, Wallet{Priv: priv, Pub: priv.PublicKey(), Tag: fmt.Sprintf("WALLET_%d", i)})
// 	}
// 	if len(ws) == 0 {
// 		return nil, errors.New("no wallets loaded from env (WALLET_X_PRIVKEY_BASE58)")
// 	}
// 	return ws, nil
// }

// // If you prefer Solana CLI-style JSON keypair files in ./keystore
// func LoadWalletsFromKeydir(dir string) ([]Wallet, error) {
// 	if dir == "" {
// 		return nil, nil
// 	}
// 	entries, err := os.ReadDir(dir)
// 	if err != nil {
// 		return nil, err
// 	}

// 	var res []Wallet
// 	for _, e := range entries {
// 		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
// 			continue
// 		}
// 		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
// 		if err != nil {
// 			return nil, err
// 		}
// 		var arr []byte
// 		if err := json.Unmarshal(raw, &arr); err != nil {
// 			return nil, err
// 		}
// 		priv := solana.PrivateKeyFromBytes(arr)
// 		res = append(res, Wallet{Priv: priv, Pub: priv.PublicKey(), Tag: e.Name()})
// 	}
// 	return res, nil
// }
