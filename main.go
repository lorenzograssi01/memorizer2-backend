package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Album struct {
	ID     int32
	Title  string
	Artist string
	Price  float64
}

var albums = []Album{
	{ID: 1, Title: "The Secret Of Us", Artist: "Gracie Abrams", Price: 24.99},
	{ID: 2, Title: "Good Riddance", Artist: "Gracie Abrams", Price: 19.99},
	{ID: 3, Title: "Midnights", Artist: "Taylor Swift", Price: 29.99},
}

func getAlbums(context *gin.Context) {
	context.IndentedJSON(http.StatusOK, albums)
}

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)
	router.Run("localhost:8080")
}
