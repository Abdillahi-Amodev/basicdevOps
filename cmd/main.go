package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type User struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
}

func main() {

	users := []User{
		{Id: 1, Name: "Abdo"},
		{Id: 2, Name: "papa"},
		{Id: 3, Name: "hawa"},
	}

	err := godotenv.load()
	if err != nil {
		fmt.Println("error during loading .env")
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"Message": "Api is running well",
		})
	})
	router.GET("/users", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"users": users,
		})
	})

	router.Run(":4004")

}
