package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"golang-pratice.com/m/simple-crud-api-no-db/comments"
	"golang-pratice.com/m/simple-crud-api-no-db/middleware"
	"golang-pratice.com/m/simple-crud-api-no-db/monster"
)

func handleOther(w http.ResponseWriter, r *http.Request) {
	log.Println("Received a non domain request")
	fmt.Fprintf(w, "Hello stranger...")
}

func handle(w http.ResponseWriter, r *http.Request) {
	log.Println("Received a request at my domain")
	fmt.Fprintf(w, "Hello domain name!")
}

func main() {

	router := http.NewServeMux()
	//router.HandleFunc("/", handleOther)
	//router.HandleFunc("vinay.com/", handle)

	handler := &monster.Handler{}
	router.HandleFunc("GET /monster/{id}", handler.FindById)
	router.HandleFunc("POST /comments", comments.NewHandler().Create)
	adminRouter := http.NewServeMux()
	adminRouter.HandleFunc("POST /monster", handler.Create)
	adminRouter.HandleFunc("PUT /monster/{id}", handler.UpdateById)
	adminRouter.HandleFunc("DELETE /monster/{id}", handler.DeleteById)

	//v1 := http.NewServeMux()
	//v1.Handle("/v1/", http.StripPrefix("/v1", router))

	stack := middleware.CreateStack(
		middleware.Logging,
		middleware.AllowCors,
		middleware.CheckPermissions,
		middleware.IsAuthenticated,
	)

	router.Handle("/", middleware.EnsureAdmin(adminRouter))
	server := &http.Server{
		Addr:    ":8080",
		Handler: stack(router),
	}

	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server:%s\n", err)
	}
	fmt.Println("Server listnening at port :8080")
}
