package main

import (
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/yrajeshtechsierra/go-lang/controllers"
)

func main() {
	router := httprouter.New()
	router.POST("/create", controllers.CreateBook)

	fmt.Println("Server started at http://localhost:8080")
	http.ListenAndServe(":8080", router)
}
