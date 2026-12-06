package handlers

import (
	"github.com/gin-gonic/gin"
)

func Health() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"status":  "ok",
			"service": "netsentinel",
		})
	}
}
