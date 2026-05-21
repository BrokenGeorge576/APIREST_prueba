package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"proyect/internal/service"
	"proyect/internal/store"
	"proyect/internal/transport"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Conectar a SQLLite
	db, err := sql.Open("sqlite3", "./books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	// Crear el table si no existe
	q := `
		CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			author TEXT NOT NULL
		)`

	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}
	// Inyectar nuestras dependencias
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)
	// Configurar las rutas
	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookByID)

	fmt.Println("Servidor arriba en http://localhost:8080")
	fmt.Println("API Endpoints:")
	fmt.Println("GET		/books			-Obtener todos los libros")
	fmt.Println("POST		/books			-Crear un nuevo libro")
	fmt.Println("GET		/books/{id}		-Obtener un libro en especifico")
	fmt.Println("PUT		/books/{id}		-Actualizar un libro")
	fmt.Println("DELETE		/books/{id}		-Eliminar un libro")
	// Empezar y escuchar al servidor
	log.Fatal(http.ListenAndServe(":8080", nil))
}

/*
Proyecto/
|____main.go
|____internal/
|	|____model/
|	|	 |____book.go
|	|____store/
|	|	 |____book_store.go
|	|____service/
|	|	 |____book_service.go
|	|____transport/
|		 |____book_handler.go
|

¿Por que esta estructura?
-model: Define nuestras estructuras de datos
-store: Maneja la base de datos (Repository Partner)
-service: Contiene la logica de negocio
-transport: Maneja HTTP requests/responses
*/
