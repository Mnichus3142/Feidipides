package collector

import (
	"context"

	"github.com/moby/moby/client"
)

func GetClient() (*client.Client, error) {
	return client.New(client.FromEnv)
}

func CheckHealth(cli *client.Client) error {
	_, err := cli.Ping(context.Background(), client.PingOptions{})
	return err
}
