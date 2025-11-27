package router

import (
	"github.com/gin-gonic/gin"
	"imgindex/api"
)

func GenerateRouter(r *gin.RouterGroup) {
	app := api.App.GenerateApi
	r.POST("pdf", app.GeneratePDFView)
	r.GET("check", app.CheckIfSigned)
}
