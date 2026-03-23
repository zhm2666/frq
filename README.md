# user 服务部署
## 构建镜像
``` 
docker build -t docker.0voice.com/tunnel:1.0.6 .
```
## 创建配置
``` 
docker config create tunnel-config config.yaml
```

## 创建证书
``` 
 docker secret create 10659ca.pem /home/0voice/tunnel/cert/ca.pem
 docker secret create 10659cert.pem /home/0voice/tunnel/cert/cert.pem
 docker secret create 10659key.pem /home/0voice/tunnel/cert/key.pem
```

## 部署
```
docker service create --name tunnel -p 4009:8080 \
--config src=prod-tunnel-config,target=/app/config.yaml \
--secret src=10659ca.pem,target=/app/cert/ca.pem \
--secret src=10659cert.pem,target=/app/cert/cert.pem \
--secret src=10659key.pem,target=/app/cert/key.pem \
-e DOCKER_HOST=https://172.16.0.10:2376 \
-e DOCKER_CERT_PATH=/app/cert \
--network tunnel-net \
--replicas 2 --limit-cpu 0.3  \
--health-cmd "curl -f http://localhost:8080/health" \
--health-interval 5s --health-retries 3 \
--with-registry-auth \
docker.0voice.com/tunnel:1.1.0
```

# tunnel网关服务部署
## 创建配置
``` 
docker config create tunnel-gateway-cron-config config.yaml
```
## 构建镜像
```shell
docker build -t docker.0voice.com/tunnel-gateway-cron:2.0.0 -f Dockerfile.gateway .
```
## 为管理节点添加标签
``` 
docker node update --label-add node.role=manager <管理节点ID>
```

## 部署服务，并且仅在管理节点上运行
``` 
docker service create --name tunnel-gateway-cron \
--config src=tunnel-gateway-cron-config,target=/app/config.yaml \
--replicas 1 --constraint 'node.labels.node.role == manager' \
--mount type=bind,source=/var/run/docker.sock,target=/var/run/docker.sock \
--with-registry-auth \
docker.0voice.com/tunnel-gateway-cron:2.0.0
```