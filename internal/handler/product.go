package handler

import "github.com/gin-gonic/gin"

func Product(c *gin.Context) {
	unknownFunction()

	c.JSON(200, gin.H{
		"message": "All products succesfull",
	})
}
