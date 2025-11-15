package main

import (
	"github.com/gin-gonic/gin"
	"todo/database"
	"todo/routes"
)

func main() {
	db := database.Connect()
	_ = db

	r := gin.Default()
	routes.RegisterRouter(r)
	r.Run(":8000")

}
