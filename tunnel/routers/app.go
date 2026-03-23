package routers

import (
	"github.com/gin-gonic/gin"
	"tunnel/controller"
)

func InitAppRouters(api *gin.RouterGroup, c *controller.App) {
	v1 := api.Group("/v1")
	v1.POST("/app", c.AddApplication)
	v1.PUT("/app", c.UpdateApplication)
	v1.GET("/app", c.GetApplication)
	v1.POST("/app/deploy", c.DeployServer)
}
