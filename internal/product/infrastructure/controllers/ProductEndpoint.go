package controllers

import (
	services "github.com/efrainpb/go-eventcore/internal/product/application"
	"github.com/efrainpb/go-eventcore/packages/api/models"
	"github.com/gorilla/mux"
	"net/http"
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
		id := mux.Vars(r)["id"]

		product, err := s.Find(id)
		if err != nil {
			models.EncodeError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		response := models.ApiResponse{
			Success: true,
			Code:    http.StatusOK,
			Message: "Find product",
			Data:    product,
		}
		models.EncodeResponse(w, response)
	}
}
