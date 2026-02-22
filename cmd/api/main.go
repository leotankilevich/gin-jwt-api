package main

import (
	httpserver "github.com/leotankilevich/gin-jwt-api/internal/http"
)

func main() {
	r := httpserver.NewRouter()
	_ = r.Run(":8080")
}
