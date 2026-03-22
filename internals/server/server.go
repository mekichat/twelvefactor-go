package server

import (
	"twelvefactor-go/internals/handler"

	"github.com/gin-gonic/gin"
)

func Start(handler *handler.ProductHandler) {

	router := gin.Default()
	router.GET("/products", handler.GetProducts)
	router.POST("/products", handler.CreateProduct)

	// Graceful shutdown can be added here ...

	router.Run(":8080") // port binding

}
