package main

import (
"context"
"os"

"github.com/aws/aws-lambda-go/events"
"github.com/aws/aws-lambda-go/lambda"
ginadapter "github.com/awslabs/aws-lambda-go-api-proxy/gin"
"github.com/gin-gonic/gin"
"imgindex/core"
"imgindex/global"
"imgindex/middleware"
"imgindex/router"
)

var ginLambda *ginadapter.GinLambda

func init() {
core.Initlogrus()
// Lambda 环境下使用 /tmp 目录
cachePath := "./cache/cache.cache"
if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
cachePath = "/tmp/cache.cache"
}

err := global.Cache.InitCache(cachePath)
if err != nil {
// Log error but don't panic as cache might not be critical or writable
}
global.Config = core.ReadConf()
}

func Handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
if ginLambda == nil {
gin.SetMode(global.Config.System.GinMode)
r := gin.Default()
r.Use(middleware.Cors())
nr := r.Group("/api")

nr.GET("/ping", func(c *gin.Context) {
c.JSON(200, gin.H{})
})

router.GenerateRouter(nr)
ginLambda = ginadapter.New(r)
}

return ginLambda.ProxyWithContext(ctx, req)
}

func main() {
if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
lambda.Start(Handler)
} else {
router.Run()
}
}
