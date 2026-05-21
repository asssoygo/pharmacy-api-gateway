package client

import (
	orderpb "github.com/asssoygo/pharmacy-proto/gen/go/order"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrderClient struct {
	Client orderpb.OrderServiceClient
	conn   *grpc.ClientConn
}

func NewOrderClient(addr string) (*OrderClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &OrderClient{
		Client: orderpb.NewOrderServiceClient(conn),
		conn:   conn,
	}, nil
}

func (c *OrderClient) Close() error {
	return c.conn.Close()
}
