package collector

import (
	"context"
	"strings"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

func GetClient() (*client.Client, error) {
	return client.New(client.FromEnv)
}

func CheckHealth(cli *client.Client) error {
	_, err := cli.Ping(context.Background(), client.PingOptions{})
	return err
}

func GetContainers(cli *client.Client) ([]container.Summary, error) {
	result, err := cli.ContainerList(context.Background(), client.ContainerListOptions{
		Filters: make(client.Filters).Add("status", "running"),
	})
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func containerName(ctr container.Summary) string {
	if len(ctr.Names) == 0 {
		return ctr.ID
	}
	return strings.TrimPrefix(ctr.Names[0], "/")
}
