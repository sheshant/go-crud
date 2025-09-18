package main 


import (
	"github.com/sheshant/go-crud/initializers"
	"github.com/sheshant/go-crud/models"
)

func init() {
 initializers.LoadEnvVariables()
 initializers.ConnectDB()
}

func main() {
 initializers.DB.AutoMigrate(&models.Todo{})
}
