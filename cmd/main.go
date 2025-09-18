package main

import (
	"github.com/gin-gonic/gin"
	"github.com/sheshant/go-crud/initializers"
	"github.com/sheshant/go-crud/routes"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectDB()
}

func main() {
	r := gin.Default()
	routes.TodoRoutes(r)
	r.Run()
}