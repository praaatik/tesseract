package worker

import (
	"fmt"
	"net/http"

	"github.com/praaatik/tesseract/logger"
)

type ErrResponse struct {
	HTTPStatusCode int
	Message        string
}

type Api struct {
	Address string
	Port    int
	Worker  *Worker
	Logger  *logger.Logger
	Router  *http.ServeMux
}

func (api *Api) initRouter() {
	api.Router = http.NewServeMux()

	// Task creation
	api.Router.HandleFunc("POST /tasks", api.StartTaskHandler)

	// Getting new tasks
	api.Router.HandleFunc("GET /tasks", api.GetTasksHandler)

	// Stopping tasks (deleting)
	api.Router.HandleFunc("DELETE /tasks/{taskID}", api.StopTaskHandler)

	// Get the statistics
	api.Router.HandleFunc("/stats", api.StatsHandler)
}

func (api *Api) Start() {
	api.initRouter()
	http.ListenAndServe(fmt.Sprintf("%s:%d", api.Address, api.Port), api.Router)
}
