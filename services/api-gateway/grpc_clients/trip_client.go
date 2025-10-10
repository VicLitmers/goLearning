package grpc_clients

import (
	"ride-sharing/shared/env"
	pb "ride-sharing/shared/proto/trip"

	"google.golang.org/grpc"
)

type tripServiceClient struct {
	Client pb.TripServiceClient
	conn   *grpc.ClientConn
}

func NewTripServiceClient() (*tripServiceClient, error) {
	tripServiceURL := env.GetString("TRIP_SERVICE_URL", "localhost:8083")
	if tripServiceURL == "" {
		tripServiceURL = "localhost:9093"
	}
	conn, err := grpc.NewClient(tripServiceURL)
	if err != nil {
		return nil, err
	}

	client := pb.NewTripServiceClient(conn)

	return &tripServiceClient{
		Client: client,
		conn:   conn,
	}, nil
}

func (c *tripServiceClient) Close() {
	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			return
		}
	}
}
