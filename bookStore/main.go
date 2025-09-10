package main

import (
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/yrajeshtechsierra/go-lang/controllers"
)

func main() {
	router := httprouter.New()

	router.POST("/book", controllers.CreateBook)
	router.GET("/books", controllers.GetBooks)
	router.GET("/books/:id", controllers.GetBooksById)
	router.PUT("/books/:id", controllers.UpdateBook)
	router.DELETE("/books/:id", controllers.DeleteBook)

	fmt.Println("Server started at http://localhost:8080")
	http.ListenAndServe(":8080", router)
}
