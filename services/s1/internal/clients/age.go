package clients

import (
	"context"
	s3pb "gen/s3"
)

type AgeClient struct {
	cli s3pb.AgeServiceClient
}

func NewAgeClient(cli s3pb.AgeServiceClient) *AgeClient {
	return &AgeClient{
		cli: cli,
	}
}

func (c *AgeClient) GetAge(name string) (int, error) {
	resp, err := c.cli.GetAge(context.Background(), &s3pb.GetAgeRequest{
		Name: name,
	})
	if err != nil {
		return 0, err
	}
	return int(resp.Age), nil
}
