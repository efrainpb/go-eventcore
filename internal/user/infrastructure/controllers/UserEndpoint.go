package controllers

import (
	services "github.com/efrainpb/go-eventcore/internal/user/application"
	"github.com/efrainpb/go-eventcore/packages/api/models"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type (
	Controller func(w http.ResponseWriter, r *http.Request)

	Endpoints struct {
		Find Controller
	}
)

func MakeEndpoints(s services.Service) Endpoints {
	return Endpoints{
		Find: makeFindEndpoint(s),
	}
}

func makeFindEndpoint(s services.Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		rawID := mux.Vars(r)["id"]
		id, err := uuid.Parse(rawID)
		if err != nil {
			models.EncodeError(w, "invalid uuid", http.StatusBadRequest)
			return
		}

		user, err := s.Find(id)
		if err != nil {
			models.EncodeError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		response := models.ApiResponse{
			Success: true,
			Code:    http.StatusOK,
			Message: "Find user",
			Data:    user,
		}
		models.EncodeResponse(w, response)
	}
}
