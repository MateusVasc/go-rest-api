package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func EnrollRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/books", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"msg": "GET Books",
			})
		})
	}
}
