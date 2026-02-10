package main

import (
	"fmt"
	"log"
	"net/http"

	"capstone/src/config"
	"capstone/src/database"
	graph "capstone/src/graph"
	"capstone/src/migration"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}
	log.Printf("Config loaded: %+v", config)

	db, err := database.GetDB(config)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	// defer database.Close()
	log.Println("Successfully connected to the database!")

	err = migration.Migrate(db)
	if err != nil {
		log.Fatalf("Error migrating database: %v", err)
	}
	log.Println("Database migrated successfully!")

	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, World!")
	})

	graphResolver := &graph.Resolver{}
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: graphResolver}))
	router.GET("/graphql", gin.WrapH(srv))
	// router.POST("/graphql",graph.CreateUser)
	router.GET("/playground", gin.WrapH(
		playground.Handler("GraphQL Playground", "/graphql"),
	))
	router.POST("/graphql", gin.WrapH(srv))
	// router.POST("/graphql",graph.CreateUser)
	router.POST("/playground", gin.WrapH(
		playground.Handler("GraphQL Playground", "/graphql"),
	))

	fmt.Println("Server is running on http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
