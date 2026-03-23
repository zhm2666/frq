package main

import (
	"flag"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"tunnel/controller"
	data2 "tunnel/data"
	"tunnel/middleware"
	"tunnel/pkg/config"
	"tunnel/pkg/db/mysql"
	"tunnel/pkg/db/redis"
	"tunnel/pkg/docker"
	domain_resolution "tunnel/pkg/domain-resolution"
	"tunnel/pkg/log"
	"tunnel/routers"
)

var (
	configFile = flag.String("config", "dev.config.yaml", "")
	// http://192.168.239.157:2376
	dockerEndpoint = flag.String("docker", "", "")
)

func main() {
	flag.Parse()
	config.InitConfig(*configFile)
	cnf := config.GetConfig()

	log.SetLevel(cnf.Log.Level)
	log.SetOutput(log.GetRotateWriter(cnf.Log.LogPath))
	log.SetPrintCaller(true)

	logger := log.NewLogger()
	logger.SetLevel(cnf.Log.Level)
	logger.SetOutput(log.GetRotateWriter(cnf.Log.LogPath))
	logger.SetPrintCaller(true)

	docker.InitDockerClient(*dockerEndpoint)
	mysql.InitMysql(cnf)
	redis.InitRedis()
	data := data2.NewData(mysql.GetDB())

	dnsFactory := domain_resolution.NewDnsFactory(cnf)
	fs := http.FileServer(http.Dir("www"))

	gin.SetMode(cnf.Http.Mode)
	r := gin.Default()
	r.Use(middleware.Cors())
	r.NoRoute(func(ctx *gin.Context) {
		fs.ServeHTTP(ctx.Writer, ctx.Request)
	})
	r.GET("/", func(ctx *gin.Context) {
		http.ServeFile(ctx.Writer, ctx.Request, "www/index.html")
	})

	r.GET("/health", func(*gin.Context) {})

	api := r.Group("/api")
	api.Use(middleware.Auth())

	appController := controller.NewApp(cnf, logger, data, dnsFactory)
	routers.InitAppRouters(api, appController)

	err := r.Run(fmt.Sprintf("%s:%d", cnf.Http.IP, cnf.Http.Port))
	if err != nil {
		log.Fatal(err)
	}
}
