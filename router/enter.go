package router

import (
	"github.com/gin-gonic/gin"
	"imgindex/global"
	"imgindex/middleware"
)

func Run() {
	gin.SetMode(global.Config.System.GinMode)
	r := gin.Default()
	r.Use(middleware.Cors())
	nr := r.Group("/api")

	nr.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{})
	})

	GenerateRouter(nr)
	addr := global.Config.System.Addr()
	r.Run(addr)
}
