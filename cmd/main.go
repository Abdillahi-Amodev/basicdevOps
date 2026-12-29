package main

import (
	"fmt"
	"os"

	"github.com/Abdillahi-Amodev/basicdevOps/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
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

	err := godotenv.Load()
	if err != nil {
		fmt.Println("error during loading .env")
	}
	port := os.Getenv("PORT")

	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	if err := router.SetTrustedProxies(nil); err != nil {
		fmt.Println("for don't trusted Proxies now")
	}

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
	router.GET("/product", handler.Product)

	if err := router.Run(":" + port); err != nil {
		panic(err)
	}

}
