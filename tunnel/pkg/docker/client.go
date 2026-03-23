package docker

import (
	"github.com/docker/docker/client"
	"tunnel/pkg/log"
)

var dockerClient client.APIClient

func InitDockerClient(endpoint string) {
	var err error
	if endpoint == "" {
		dockerClient, err = client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation(), client.WithTLSClientConfigFromEnv())
		if err != nil {
			log.Fatal(err)
		}
	} else {
		dockerClient, err = client.NewClientWithOpts(client.WithHost(endpoint), client.WithAPIVersionNegotiation(), client.WithTLSClientConfig("cert/ca.pem", "cert/cert.pem", "cert/key.pem"))
		if err != nil {
			log.Fatal(err)
		}
	}
}
func GetDockerClient() client.APIClient {
	return dockerClient
}
