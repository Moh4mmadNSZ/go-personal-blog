package main

import (
	"fmt"
	"net/http"

	"my-blog/internal/router"
)

func main() {

	r := router.SetupRouter()

	fmt.Println(
		"Server running on :8080",
	)

	err := http.ListenAndServe(
		":8080",
		r,
	)

	if err != nil {
		panic(err)
	}

}
