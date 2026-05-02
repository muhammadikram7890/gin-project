package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	// iniisialisasi gin router
	router := gin.Default()

	// middleware: logger
	router.Use(gin.Logger())

	// middleware: fecovery
	router.Use(gin.Recovery())

	// route definition
	router.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello, World",
		})
	})

	router.GET("/halo/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(200, gin.H{
			"message": "Hallo" + name + "!",
		})
	})

	router.POST("/login", func(c *gin.Context) {
		var loginData struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		if err := c.ShouldBindJSON(&loginData); err != nil {
			c.JSON(400, gin.H{
				"error": "Invalid request body",
			})
			return
		}

		if loginData.Email == "contoh@gmail.com" && loginData.Password == "123456" {
			c.JSON(200, gin.H{
				"message": "Login Sukses",
			})
		} else {
			c.JSON(401, gin.H{
				"error": "Invalid credential",
			})
		}
	})

	router.Run(":8080")
}
