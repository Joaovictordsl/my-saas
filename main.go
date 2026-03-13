package main

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Response struct {
	ID      uuid.UUID `json:"id"`
	Message string    `json:"message" binding:"required, min=0"`
	Status  int       `json:"status"`
}

func main() {
	r := gin.Default()

	database := []Response{}

	obj := Response{uuid.New(), "Looking good :)", 200}
	database = append(database, obj)

	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, database)
	})

	r.POST("/", func(ctx *gin.Context) {
		var newRes Response
		err := ctx.ShouldBind(&newRes)
		if err != nil {
			ctx.Abort()
			return
		}

		newRes.ID = uuid.New()

		database = append(database, newRes)

		ctx.JSON(200, newRes)
	})

	r.GET("/:id", func(ctx *gin.Context) {
		id := ctx.Param("id")

		for _, item := range database {
			if item.ID.String() == id {
				ctx.JSON(200, item)

				return
			}
		}

		ctx.JSON(404, gin.H{
			"error": "Nao Encontrado",
			"id":    id,
		})
	})

	r.GET("/response", func(ctx *gin.Context) {
		id := ctx.Query("id")

		for _, item := range database {
			if item.ID.String() == id {
				ctx.JSON(200, item)
				return
			}
		}

		ctx.JSON(404, gin.H{
			"error": "Nao encontrado",
			"id":    id,
		})
	})

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
