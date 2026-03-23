package nginx_gateway

import (
	"bytes"
	"context"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/swarm"
	"github.com/redis/go-redis/v9"
	"time"
	"tunnel/data"
	app_cache "tunnel/internal/app-cache"
	"tunnel/pkg/config"
	redis2 "tunnel/pkg/db/redis"
	"tunnel/pkg/docker"
	"tunnel/pkg/log"
	"tunnel/pkg/zerror"
)

type Gateway struct {
	config   *config.Config
	log      log.ILogger
	data     data.IData
	appCache *app_cache.AppCache
	redisCli redis.UniversalClient
}

func NewGateway(config *config.Config, log log.ILogger, data data.IData) *Gateway {
	appCache := app_cache.NewAppCache(config, log, data)
	redisCli := redis2.Get()
	return &Gateway{
		config:   config,
		log:      log,
		data:     data,
		appCache: appCache,
		redisCli: redisCli,
	}
}

func (gw *Gateway) Deploy() error {
	status, err := gw.appCache.GetDeployStatus()
	if err != nil {
		gw.log.Error(err)
		return err
	}
	if status == app_cache.Deployed {
		return nil
	}
	mp, err := gw.appCache.GetAll()
	if err != nil {
		gw.log.Error(err)
		return err
	}

	serverConf := gw.generateConf(mp)
	if serverConf == "" {
		err = zerror.NewByMsg("服务配置获取失败")
		gw.log.Error(err)
		return err
	}
	configData := []byte(serverConf)

	ctx := context.Background()
	cli := docker.GetDockerClient()
	serviceName := gw.config.NginxGateway.AppName
	service, err := docker.GetService(cli, serviceName)
	if err != nil {
		gw.log.Error(err)
		return err
	}
	if service.ID != "" {
		configName := service.Spec.TaskTemplate.ContainerSpec.Configs[0].ConfigName
		config, err := docker.GetConfig(cli, configName)
		if err != nil {
			gw.log.Error(err)
			return err
		}
		data := config.Spec.Data
		if bytes.Equal(configData, data) {
			return nil
		}
	}
	//根据时间戳创建配置
	configName := fmt.Sprintf("%s-%x.conf", serviceName, time.Now().Unix())
	configSpec := swarm.ConfigSpec{
		Annotations: swarm.Annotations{
			Name:   configName,
			Labels: map[string]string{"app": serviceName},
		},
		Data: configData,
	}
	configCreateRes, err := cli.ConfigCreate(ctx, configSpec)
	if err != nil {
		gw.log.Error(err, configCreateRes)
		return err
	}

	swarmPorts := []swarm.PortConfig{{
		PublishedPort: gw.config.NginxGateway.Port,
		TargetPort:    80,
	}}
	serviceSpec := swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name:   serviceName,
			Labels: map[string]string{"app": gw.config.NginxGateway.AppName},
		},
		TaskTemplate: swarm.TaskSpec{
			ContainerSpec: &swarm.ContainerSpec{
				Image: gw.config.NginxGateway.Image,
				Configs: []*swarm.ConfigReference{
					{
						File: &swarm.ConfigReferenceFileTarget{
							Name: gw.config.NginxGateway.ConfigPath + "/" + configName,
							UID:  "0",
							GID:  "0",
						},
						ConfigID:   configCreateRes.ID,
						ConfigName: configName,
					},
				},
			},
			RestartPolicy: &swarm.RestartPolicy{
				Condition: swarm.RestartPolicyConditionAny,
			},
		},
		Mode: swarm.ServiceMode{Global: &swarm.GlobalService{}},
		EndpointSpec: &swarm.EndpointSpec{
			Ports: swarmPorts,
		},
	}

	if service.ID == "" {
		opts := types.ServiceCreateOptions{}
		_, err = cli.ServiceCreate(ctx, serviceSpec, opts)
		if err != nil {
			gw.log.Error(err)
			return err
		}
	} else {
		opts := types.ServiceUpdateOptions{}
		_, err = cli.ServiceUpdate(ctx, service.ID, service.Version, serviceSpec, opts)
		if err != nil {
			gw.log.Error(err)
			return err
		}
	}

	err = gw.appCache.SetDeployStatus(app_cache.Deployed)
	if err != nil {
		gw.log.Error(err)
		return err
	}

	return nil
}

var serverConfTemplate = `server {
        listen       80;
        server_name  %s;
        location / {
            proxy_pass %s;
        }
}`

func (gw *Gateway) generateConf(mp map[string]string) string {
	confStr := ""
	for k, v := range mp {
		confStr += fmt.Sprintf(serverConfTemplate, k, v)
		confStr += "\n"
	}
	return confStr
}
