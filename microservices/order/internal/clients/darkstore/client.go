package darkstore

import (
	"fmt"

	"order/internal/pb/darkstore/darkstore_api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	client darkstore_api.DarkStoreServiceClient
}

func NewClient(address string) (*Client, error) {
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("создание клиента Darkstore: %w", err)
	}

	return &Client{
		conn:   conn,
		client: darkstore_api.NewDarkStoreServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}
