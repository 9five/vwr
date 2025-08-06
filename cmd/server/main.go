package main

import (
	"waitingRoom/cmd/server/di"
	"waitingRoom/config"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func setupRouter(router *gin.Engine) {
	engine := di.NewEngine(config.Rdb, &config.WebsocketUpgrader)
	setupCORS(router)
	engine.SetupSystem(router)
	engine.SetupQueue(router)
}

func setupCORS(router *gin.Engine) {
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = config.AllowOrigin
	corsConfig.AllowCredentials = true
	corsConfig.AllowHeaders = append(corsConfig.AllowHeaders, "Authorization")
	router.Use(cors.New(corsConfig))
}

func main() {
	gin.SetMode(config.GinMode)
	r := gin.Default()
	setupRouter(r)
	r.Run(":8000")
}
