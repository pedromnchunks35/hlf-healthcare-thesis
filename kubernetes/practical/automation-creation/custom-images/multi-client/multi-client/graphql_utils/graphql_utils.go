package graphql_utils

import (
	"fmt"
	"multi-client/graphql_utils/schema"
	"net/http"

	gqlhandler "github.com/graphql-go/graphql-go-handler"
)

func StartGraphqlServer() error {
	sch, err := schema.CreateSchema()
	if err != nil {
		return err
	}
	h := gqlhandler.New(&gqlhandler.Config{
		Schema:   &sch,
		Pretty:   true,
		GraphiQL: true,
	})
	// Define your HTTP handler function
	http.HandleFunc("/graphql", func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from all origins
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// Allow additional headers
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		// Allow all HTTP methods
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")

		// Handle CORS preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Serve GraphQL requests
		h.ServeHTTP(w, r)
	})
	fmt.Printf("Server will start in localhost:%v", 8080)
	fmt.Println("")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		return err
	}
	return nil
}
