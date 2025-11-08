package main

import (
	"golang-pratice.com/m/simple-crud-api-no-db/monster"
	"net/http"
)

func loadRoutes(router *http.ServeMux) {
	handler := &monster.Handler{}

	router.HandleFunc("POST /monster", handler.Create)
	router.HandleFunc("PUT /monster/{id}", handler.UpdateById)
	router.HandleFunc("GET /monster/{id}", handler.FindById)
	router.HandleFunc("DELETE /monster/{id}", handler.DeleteById)

}
