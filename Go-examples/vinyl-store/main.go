package main

import (
	"log"
	"vinyl-store/config"
	"vinyl-store/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Configuración del router
	router := gin.Default()
	config.InitDB()
	config.DB.AutoMigrate()

	// Endpoints
	router.GET("/albums", handlers.GetAlbums)
	router.GET("/albums/:id", handlers.GetAlbumsById)
	router.POST("/albums", handlers.PostAlbums)
	router.PUT("/albums/:id", handlers.PutAlbumById)
	router.DELETE("/albums/:id", handlers.DeleteById)

	// Iniciar el servidor en el puerto 80
	if err := router.Run(":80"); err != nil {
		log.Fatal("Error al iniciar el servidor:", err)
	}
}