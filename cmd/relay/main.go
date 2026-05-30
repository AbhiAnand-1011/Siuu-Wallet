package main

import (
	"time"

	"siuu-wallet/internal/api"
	"siuu-wallet/internal/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	storage.InitDB("siuu.db")

	r := gin.Default()
	r.POST("/register", api.RegisterUser)
	r.GET("/profile/:id", api.GetUserProfile)
	r.GET("/commitments", api.GetGlobalCommitments)

	secure := r.Group("/")

	secure.Use(api.RateLimit(5, time.Minute))
	secure.Use(api.RequireSignature())

	{
		secure.POST("/sync", api.SyncUserState)
		secure.POST("/transfer", api.HandlePrivateTransfer)
		secure.POST("/deposit", api.HandleDeposit)
	}

	r.Run(":8080")
}
