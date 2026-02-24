package api

import (
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
	"encoding/json"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"net/http"
	"os"
	"strings"
	"time"
)

type (
	Routes struct {
		log logcontract.Logger
		app *mux.Router
	}
	Group struct {
		group mux.Router
	}
	HealthResponse struct {
		Status string `json:"status"`
	}
)

func NewRoutes(log logcontract.Logger) Routes {
	r := Routes{
		app: mux.NewRouter(),
		log: log,
	}

	r.app.HandleFunc("/*", healthHandler).Methods("OPTIONS")
	r.app.HandleFunc("/", healthHandler).Methods("GET")
	r.app.HandleFunc("/health", healthHandler).Methods("GET")

	return r
}

func (r *Routes) Logger() logcontract.Logger {
	return r.log
}

func (r *Routes) Run() error {

	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "*"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	headersOk := handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"})
	originsOk := handlers.AllowedOrigins(strings.Split(allowedOrigins, ","))
	methodsOk := handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "OPTIONS", "DELETE", "PATCH"})

	srv := &http.Server{
		Handler:      handlers.CORS(headersOk, originsOk, methodsOk)(r.app),
		Addr:         ":" + port,
		ReadTimeout:  20 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	err := srv.ListenAndServe()
	if err != nil {
		return err
	}
	return nil
}

func (r *Routes) GetApp() *mux.Router {
	return r.app
}

func (r *Routes) Group(path string) *mux.Router {
	return r.app.PathPrefix(path).Subrouter()
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status: "OK",
	}

	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
