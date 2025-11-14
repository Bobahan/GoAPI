package http

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HttpServer struct {
	handlers *HttpHandlers
}

func NewHttpServer(handlers *HttpHandlers) *HttpServer {
	return &HttpServer{
		handlers: handlers,
	}
}

func (s *HttpServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/tasks").Methods("POST").HandlerFunc(s.handlers.HandleCreateTask)
	router.Path("/tasks/{title}").Methods("GET").HandlerFunc(s.handlers.HandleGetTask)
	router.Path("/tasks").Methods("GET").Queries("completed", "false").HandlerFunc(s.handlers.HandleGetUncompletedTasks)
	router.Path("/tasks").Methods("GET").HandlerFunc(s.handlers.HandleGetTasks)
	router.Path("/tasks/{title}").Methods("PATCH").HandlerFunc(s.handlers.HandleCompleteTask)
	router.Path("/tasks/{title}").Methods("DELETE").HandlerFunc(s.handlers.HandleDeleteTask)

	if err := http.ListenAndServe(":8000", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}
