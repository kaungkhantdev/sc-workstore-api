package main

import (
	"fmt"
	"worldstore-api/internal/handler/rest"
)

func main() {
	// Start the server
	runServer()
}

func runServer() {
	fmt.Println("hello, I am GO")
	server := rest.NewServer()

	fmt.Println("Server address: ", server.Addr)
	err := server.ListenAndServe()

	if err != nil {
		panic(fmt.Sprintf("cannot start server: %s", err))
	}
}
