package controllers

import (
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func CreateBook(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	fmt.Fprintf(w, `{"message": "Book created successfully"}`)
}
