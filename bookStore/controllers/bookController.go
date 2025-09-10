package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/yrajeshtechsierra/go-lang/model"
)

var books []model.BookModel
var nextID = 1

func CreateBook(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var book model.BookModel

	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	book.Id = nextID
	nextID++
	books = append(books, book)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)

}

func GetBooks(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	json.NewEncoder(w).Encode(books)
}

func GetBooksById(w http.ResponseWriter, r *http.Request, param httprouter.Params) {
	id, _ := strconv.Atoi(param.ByName("id"))

	for _, book := range books {
		if book.Id == id {
			json.NewEncoder(w).Encode(book)
			return
		}
	}
	http.Error(w, "Book not found", http.StatusNotFound)
}

func UpdateBook(w http.ResponseWriter, r *http.Request, param httprouter.Params) {
	id, _ := strconv.Atoi(param.ByName("id"))
	var updatedBook model.BookModel

	if err := json.NewDecoder(r.Body).Decode(&updatedBook); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i, book := range books {
		if book.Id == id {
			updatedBook.Id = id
			books[i] = updatedBook
			json.NewEncoder(w).Encode(updatedBook)
			return
		}
	}
	http.Error(w, "Book not found", http.StatusNotFound)
}

func DeleteBook(w http.ResponseWriter, r *http.Request, param httprouter.Params) {

	id, _ := strconv.Atoi(param.ByName("id"))

	for i, book := range books {
		if book.Id == id {
			books = append(books[:i], books[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}
