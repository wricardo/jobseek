package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/wricardo/jobseek/graph"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	resolver := graph.NewResolver()

	srv := handler.NewDefaultServer(
		graph.NewExecutableSchema(graph.Config{
			Resolvers: resolver,
		}),
	)

	http.Handle("/", playground.Handler("JobSeek GraphQL", "/query"))
	http.Handle("/query", srv)

	addr := ":" + port
	log.Printf("server running at http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
