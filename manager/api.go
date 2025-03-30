package manager

import (
	"fmt"
	"github.com/praaatik/tesseract/logger"
	"net/http"
)

type ErrResponse struct {
	HTTPStatusCode int
	Message        string
}

type Api struct {
	Address string
	Port    int
	Manager *Manager
	Router  *http.ServeMux
	Logger  *logger.Logger
}

func (api *Api) initRouter() {
	api.Router = http.NewServeMux()

	// Task creation
	api.Router.HandleFunc("POST /tasks", api.StartTaskHandler)

	// Getting new tasks
	api.Router.HandleFunc("GET /tasks", api.GetTasksHandler)

	// Stopping tasks (deletingn)
	api.Router.HandleFunc("DELETE /tasks/{taskID}", api.StopTaskHandler)
}

func (api *Api) Start() {
	api.initRouter()
	http.ListenAndServe(fmt.Sprintf("%s:%d", api.Address, api.Port), api.Router)
}
