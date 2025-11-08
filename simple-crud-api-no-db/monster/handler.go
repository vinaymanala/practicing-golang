package monster

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Handler struct{}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	log.Println("received request to create a monster")
	fmt.Fprintf(w, "Monster created!")
}

func (h *Handler) FindById(w http.ResponseWriter, r *http.Request) {
	log.Println("handling READ request - Method:", r.Method)
	monster, exists := loadMonsters()[r.PathValue("id")]
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(monster)
}
func (h *Handler) UpdateById(w http.ResponseWriter, r *http.Request) {
	log.Println("handling UPDATE request - Method", r.Method)
}
func (h *Handler) DeleteById(w http.ResponseWriter, r *http.Request) {
	log.Println("handling DELETE request - Method", r.Method)
}
func (h *Handler) PatchById() {}
func (h *Handler) Options()   {}
