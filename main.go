package main

import (
	"fmt"
	"go-fram/config"
	"go-fram/internal"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	dialect := os.Getenv("DB_DIALECT")
	if dialect == "" {
		dialect = "sqlite"
	}
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "auth.db"
	}
	db, err := config.ConnectDB(dialect, dsn)
	if err != nil {
		panic(err)
	}
	db.AutoMigrate(&internal.User{})

	r := gin.Default()
	r.POST("/register", internal.Register(db))
	r.POST("/login", internal.Login(db))
	r.GET("/protected", internal.AuthMiddleware(), func(ctx *gin.Context) {
		fmt.Println("Protected route accessed")
	},func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "You are authenticated!"})
	})

	r.Run(":8080")
}
