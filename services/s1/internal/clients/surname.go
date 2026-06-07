package clients

import (
	"context"
	s2pb "gen/s2"
)

type SurnmaeClient struct {
	cli s2pb.SurnameServiceClient
}

func NewSurnmaeClient(cli s2pb.SurnameServiceClient) *SurnmaeClient {
	return &SurnmaeClient{
		cli: cli,
	}
}

func (c *SurnmaeClient) GetSurname(name string) (string, error) {
	resp, err := c.cli.GetSurnme(context.Background(), &s2pb.GetSurnmeRequest{
		Name: name,
	})
	if err != nil {
		return "", err
	}
	return resp.Surname, nil
}
