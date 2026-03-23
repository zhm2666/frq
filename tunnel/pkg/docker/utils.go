package docker

import (
	"context"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/swarm"
	"github.com/docker/docker/client"
)

func GetService(cli client.APIClient, name string) (service swarm.Service, err error) {
	serviceFilter := filters.NewArgs()
	serviceFilter.Add("name", name)
	services, err := cli.ServiceList(context.Background(), types.ServiceListOptions{Filters: serviceFilter})
	if err != nil {
		return
	}
	for _, s := range services {
		if s.Spec.Name == name {
			service = s
			return
		}
	}
	return
}
func GetConfig(cli client.APIClient, name string) (config swarm.Config, err error) {
	configFilter := filters.NewArgs()
	configFilter.Add("name", name)
	configs, err := cli.ConfigList(context.Background(), types.ConfigListOptions{Filters: configFilter})
	if err != nil {
		return
	}
	for _, c := range configs {
		if c.Spec.Name == name {
			config = c
			return
		}
	}
	return
}

func GetNetwork(cli client.APIClient, name, driver string) (net network.Summary, err error) {
	networks, err := cli.NetworkList(context.Background(), network.ListOptions{
		Filters: filters.NewArgs(filters.Arg("name", name), filters.Arg("driver", driver)),
	})
	if err != nil {
		return
	}
	for _, n := range networks {
		net = n
		return
	}
	return
}
