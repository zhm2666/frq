package controller

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/swarm"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/url"
	"strings"
	"time"
	app_cache "tunnel/internal/app-cache"
	"tunnel/pkg/constants"
	"tunnel/pkg/docker"
	"tunnel/pkg/zerror"
)

func (c *App) getServiceName(serverID int64) string {
	serviceName := fmt.Sprintf("%s-%d", c.config.TunnelServer.AppName, serverID)
	return serviceName
}
func (c *App) DeployServer(ctx *gin.Context) {
	value, exists := ctx.Get("User.ID")
	userID := value.(int64)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, nil)
		return
	}
	serverData := c.data.NewTunnelServerData()
	server, err := serverData.GetByUserID(userID)
	if err != nil {
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	if server == nil {
		err = zerror.NewByMsg("请先创建应用")
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}

	appData := c.data.NewTunnelAppData()
	apps, err := appData.GetByServerID(server.ID)
	if err != nil {
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	if len(apps) == 0 {
		err = zerror.NewByMsg("请先创建应用")
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	if server.Deploy == constants.ServerDeployed {
		ctx.JSON(http.StatusOK, gin.H{
			"service_name":  c.getServiceName(server.ID),
			"client_config": server.ClientConfig,
			"apps":          apps,
		})
		return
	}

	addrData := c.data.NewTunnelAddrData()
	addrs, err := addrData.GetAddrList(userID)
	if err != nil {
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	addrs, err = c.assignPorts(apps, addrs)
	if err != nil {
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	// 缓存设置
	n, err := c.appCache.SetList(apps)
	if err != nil {
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	if n > 0 {
		err = c.appCache.SetDeployStatus(app_cache.TodoDeploy)
		if err != nil {
			c.log.Error(err)
			ctx.JSON(http.StatusInternalServerError, nil)
			return
		}
	}

	tunnelServerConf, tunnelClientConf, err := c.generateConfig(server, apps, addrs)
	// 域名解析
	dns := c.dnsFactory.NewDns()
	for _, app := range apps {
		if len(app.CustomDomains) == 0 {
			err = zerror.NewByMsg("域名生成失败")
			c.log.Error(err)
			ctx.JSON(http.StatusInternalServerError, nil)
			return
		}
		subdomain := fmt.Sprintf("%s.%s", url.QueryEscape(app.CustomDomains[0]), c.config.TunnelClient.RootDomain)
		exists, err := dns.CheckSubDomainExists(subdomain)
		if err != nil {
			c.log.Error(err)
			ctx.JSON(http.StatusInternalServerError, nil)
			return
		}
		if exists {
			continue
		}
		rr := strings.Replace(subdomain, fmt.Sprintf(".%s", c.config.AliYunDomain.RootDomain), "", 1)
		typ := "A"
		value := c.config.TunnelServer.IP
		recordID, err := dns.AddSubDomainRecord(rr, typ, value)
		if err != nil {
			c.log.Error(err)
			ctx.JSON(http.StatusInternalServerError, nil)
			return
		}
		dns.UpdateSubDomainRemark(recordID, "tunnel1 课程生成域名")
	}

	// 服务部署
	ports := make(map[uint32]string)
	for _, addr := range addrs {
		ports[uint32(addr.Port)] = "tcp"
	}
	serviceName, err := c.deploy(server.ID, tunnelServerConf, ports)
	if err != nil {
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	server.Deploy = constants.ServerDeployed
	server.UpdateAt = time.Now().Unix()
	server.ServerConfig = string(tunnelServerConf)
	server.ClientConfig = string(tunnelClientConf)
	err = serverData.UpdateConfigs(server)
	if err != nil {
		c.log.Error(err)
		ctx.JSON(http.StatusInternalServerError, nil)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"service_name":  serviceName,
		"client_config": server.ClientConfig,
		"apps":          apps,
	})
	return
}

func (c *App) deploy(serverID int64, configData []byte, ports map[uint32]string) (string, error) {
	ctx := context.Background()
	cli := docker.GetDockerClient()

	serviceName := c.getServiceName(serverID)
	service, err := docker.GetService(cli, serviceName)
	if err != nil {
		c.log.Error(err)
		return "", err
	}
	if service.ID != "" {
		configName := service.Spec.TaskTemplate.ContainerSpec.Configs[0].ConfigName
		config, err := docker.GetConfig(cli, configName)
		if err != nil {
			c.log.Error(err)
			return "", err
		}
		data := config.Spec.Data
		if bytes.Equal(configData, data) {
			return serviceName, nil
		}
	}
	authRegistry := ""
	if c.config.DockerRegistry.UserName != "" {
		auth := map[string]string{
			"username":      c.config.DockerRegistry.UserName,
			"password":      c.config.DockerRegistry.Password,
			"serveraddress": c.config.DockerRegistry.ServerAddr,
		}
		authBytes, err := json.Marshal(auth)
		if err != nil {
			c.log.Error(err)
			return "", err
		}
		authRegistry = base64.URLEncoding.EncodeToString(authBytes)
	}
	configName := fmt.Sprintf("%s-%d-%x", c.config.TunnelServer.AppName, serverID, time.Now().Unix())
	configSpec := swarm.ConfigSpec{
		Annotations: swarm.Annotations{
			Name:   configName,
			Labels: map[string]string{"app": c.config.TunnelServer.AppName, "server_id": fmt.Sprintf("%d", serverID)},
		},
		Data: configData,
	}
	configCreateRes, err := cli.ConfigCreate(ctx, configSpec)
	if err != nil {
		c.log.Error(err)
		return "", err
	}

	netName := c.config.TunnelServer.Network
	net, err := docker.GetNetwork(cli, netName, "overlay")
	if err != nil {
		c.log.Error(err)
		return "", err
	}
	if net.ID == "" {
		_, err := cli.NetworkCreate(ctx, netName, network.CreateOptions{Driver: "overlay"})
		if err != nil {
			c.log.Error(err)
			return "", err
		}
	}
	swarmPorts := make([]swarm.PortConfig, 0)
	for port, protocol := range ports {
		swarmPorts = append(swarmPorts, swarm.PortConfig{PublishedPort: port, TargetPort: port, Protocol: swarm.PortConfigProtocol(protocol)})
	}
	serviceSpec := swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name:   serviceName,
			Labels: map[string]string{"app": c.config.TunnelServer.AppName, "server_id": fmt.Sprintf("%d", serverID)},
		},
		TaskTemplate: swarm.TaskSpec{
			ContainerSpec: &swarm.ContainerSpec{
				Image: c.config.TunnelServer.Image,
				Configs: []*swarm.ConfigReference{
					{
						File: &swarm.ConfigReferenceFileTarget{
							Name: c.config.TunnelServer.ConfigName,
							UID:  "0",
							GID:  "0",
						},
						ConfigID:   configCreateRes.ID,
						ConfigName: configName,
					},
				},
			},
			Resources: &swarm.ResourceRequirements{
				Limits: &swarm.Limit{
					NanoCPUs:    c.config.ServerResource.Limit.CPU * 1000 * 1000,
					MemoryBytes: c.config.ServerResource.Limit.Memory * 1024 * 1024,
				},
				Reservations: &swarm.Resources{
					NanoCPUs:    c.config.ServerResource.Reservation.CPU * 1000 * 1000,
					MemoryBytes: c.config.ServerResource.Reservation.Memory * 1024 * 1024,
				},
			},
			RestartPolicy: &swarm.RestartPolicy{
				Condition: swarm.RestartPolicyConditionAny,
			},
			Networks: []swarm.NetworkAttachmentConfig{
				{Target: netName},
			},
		},
		Mode: swarm.ServiceMode{Replicated: &swarm.ReplicatedService{Replicas: &c.config.TunnelServer.Replicas}},
		EndpointSpec: &swarm.EndpointSpec{
			Ports: swarmPorts,
		},
	}
	if service.ID == "" {
		opts := types.ServiceCreateOptions{}
		if authRegistry != "" {
			opts.EncodedRegistryAuth = authRegistry
			opts.QueryRegistry = true
		}
		_, err = cli.ServiceCreate(ctx, serviceSpec, opts)
		if err != nil {
			c.log.Error(err)
			return "", err
		}
	} else {
		opts := types.ServiceUpdateOptions{}
		if authRegistry != "" {
			opts.EncodedRegistryAuth = authRegistry
			opts.QueryRegistry = true
		}
		_, err = cli.ServiceUpdate(ctx, service.ID, service.Version, serviceSpec, opts)
		if err != nil {
			c.log.Error(err)
			return "", err
		}
	}
	return serviceName, nil
}
