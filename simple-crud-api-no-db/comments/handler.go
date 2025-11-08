package comments

import (
	"log"
	"net/http"

	"golang-pratice.com/m/simple-crud-api-no-db/middleware"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value(middleware.AuthUserID).(string)
	if !ok {
		log.Println("invalid userId")
		w.WriteHeader(http.StatusBadRequest)
	}

	log.Println("creating comment for user", userId)

	w.Write([]byte("comment created for: " + userId))
}
