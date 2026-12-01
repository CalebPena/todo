package main

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"os"
	"todo/auth"
	"todo/database"
	"todo/push"
	"todo/reminder"
	"todo/todo"
	"todo/util"
)

func init() {
	if !util.IsDebug {
		gin.SetMode(gin.ReleaseMode)
	}
}

var i int = 0

func Hello(c *gin.Context) {
	debugStr := "off"
	if util.IsDebug {
		debugStr = "on"
	}

	user := auth.GetUser(c)

	fmt.Fprintf(c.Writer, "Hello %d. Debug mode is %s. Your email is %s", i, debugStr, user.Email)
	i++
}

func main() {
	db, err := database.InitDb()

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	notifications, err := push.New(db)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go notifications.Run(ctx)

	r := gin.Default()

	r.Use(database.DbMiddleware(db))
	r.GET("/healthz", func(c *gin.Context) {
		if err := db.PingContext(c.Request.Context()); err != nil {
			c.Status(503)
			return
		}
		c.Status(200)
	})

	auth.Router(r.Group("/auth"))
	r.POST("/push/actions", notifications.Action)
	r.Any("/mcp", auth.MCPAuthMiddleware, todo.MCPHandler)

	p := r.Group("/")
	p.Use(auth.AuthMiddleware)

	p.GET("/ping", Hello)
	auth.MCPTokenRoutes(p.Group("/mcp-tokens"))
	todo.Router(p.Group("/todos"))
	reminder.TaskRoutes(p.Group("/todos"))
	reminder.QuicksetRoutes(p.Group("/reminder-quicksets"))
	notifications.Routes(p.Group("/push"))

	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("BACKEND_PORT")
	}
	if port == "" {
		port = "8080"
	}
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
