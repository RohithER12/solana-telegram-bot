package solana

import (
	"context"

	"github.com/gagliardetto/solana-go/rpc"
)

type Client struct {
	RPC *rpc.Client
}

func NewClient(rpcURL string) *Client {
	return &Client{RPC: rpc.New(rpcURL)}
}

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.RPC.GetVersion(ctx)
	return err
}
