package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	type Response struct {
		Message string `json:"message"`
		Status  int    `json:"status"`
	}

	database := []Response{}

	obj := Response{"Hey", 200}

	database = append(database, obj)

	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, database)
	})

	r.POST("/", func(ctx *gin.Context) {
		var newRes Response

		err := ctx.ShouldBind(&newRes)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   "Erro ao decoding JSON",
				"details": err.Error(),
			})
			return
		}

		database = append(database, newRes)
		ctx.JSON(http.StatusOK, newRes)
	})

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
