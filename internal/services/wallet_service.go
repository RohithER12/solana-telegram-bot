package services

// import (
// 	"context"
// 	"errors"

// 	sol "solanatelegrmbot/internal/solana"
// )

// type WalletService struct {
// 	Client  *sol.Client
// 	Wallets []sol.Wallet
// 	Network string
// }

// func (s *WalletService) Get(i int) (sol.Wallet, error) {
// 	if i < 0 || i >= len(s.Wallets) {
// 		return sol.Wallet{}, errors.New("invalid wallet index")
// 	}
// 	return s.Wallets[i], nil
// }

// func (s *WalletService) Address(i int) (string, error) {
// 	w, err := s.Get(i)
// 	if err != nil {
// 		return "", err
// 	}
// 	return w.Pub.String(), nil
// }

// func (s *WalletService) Transfer(ctx context.Context, fromIdx int, to string, amount float64) (string, error) {
// 	w, err := s.Get(fromIdx)
// 	if err != nil {
// 		return "", err
// 	}
// 	sig, err := sol.TransferSOL(ctx, s.Client, w, to, amount)
// 	if err != nil {
// 		return "", err
// 	}
// 	return sol.ExplorerURL(s.Network, sig), nil
// }
