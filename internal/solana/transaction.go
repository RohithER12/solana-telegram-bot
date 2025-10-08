package solana

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/program/system"
	"github.com/gagliardetto/solana-go/rpc"
)

const LamportsPerSOL = 1_000_000_000

func TransferSOL(ctx context.Context, c *Client, from Wallet, toAddr string, amountSOL float64) (solana.Signature, error) {
	to := solana.MustPublicKeyFromBase58(toAddr)

	// Get a fresh blockhash
	bhResp, err := c.RPC.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return solana.Signature{}, err
	}

	lamports := uint64(amountSOL * LamportsPerSOL)

	ix := system.NewTransferInstruction(lamports, from.Pub, to).Build()
	tx, err := solana.NewTransaction(
		[]solana.Instruction{ix},
		bhResp.Value.Blockhash,
		solana.TransactionPayer(from.Pub),
	)
	if err != nil {
		return solana.Signature{}, err
	}

	_, err = tx.Sign(func(pub solana.PublicKey) *solana.PrivateKey {
		if pub.Equals(from.Pub) {
			return &from.Priv
		}
		return nil
	})
	if err != nil {
		return solana.Signature{}, err
	}

	sig, err := c.RPC.SendTransaction(ctx, tx)
	if err != nil {
		return solana.Signature{}, err
	}

	return sig, nil
}

func ExplorerURL(network string, sig solana.Signature) string {
	base := map[string]string{
		"devnet":  "https://explorer.solana.com/tx/%s?cluster=devnet",
		"testnet": "https://explorer.solana.com/tx/%s?cluster=testnet",
		"mainnet": "https://explorer.solana.com/tx/%s",
	}[network]
	if base == "" {
		base = "https://explorer.solana.com/tx/%s?cluster=devnet"
	}
	return fmt.Sprintf(base, sig.String())
}
