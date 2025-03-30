package worker

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/praaatik/tesseract/task"
)

// StartTaskHandler will handle the start task request from the Manager
func (api *Api) StartTaskHandler(w http.ResponseWriter, r *http.Request) {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()

	api.Logger.Debug(fmt.Sprintf("worker: StartTaskHandler reached with data - %v\n", d))

	te := task.Event{}
	err := d.Decode(&te)
	if err != nil {
		var msg = fmt.Sprintf("worker: Error unmarshalling body: %v\n", err)
		api.Logger.Error(msg)
		w.WriteHeader(http.StatusBadRequest)
		e := ErrResponse{
			HTTPStatusCode: http.StatusBadRequest,
			Message:        msg,
		}
		json.NewEncoder(w).Encode(e)
		return
	}
	api.Worker.AddTask(te.Task)
	api.Logger.Info(fmt.Sprintf("Added task %v\n", te.Task.ID))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(te.Task)

	return
}

func (api *Api) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(api.Worker.GetTasks())
}

func (api *Api) StopTaskHandler(w http.ResponseWriter, r *http.Request) {
	pathSegments := strings.Split(r.URL.Path, "/")
	taskId := pathSegments[len(pathSegments)-1]

	if taskId == "" {
		api.Logger.Error("No taskID in the request\n")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	tID, err := uuid.Parse(taskId)
	if err != nil {
		api.Logger.Error("Invalid taskID format: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	taskToStop, ok := api.Worker.TaskDb[tID]
	if !ok {
		api.Logger.Error("No task with ID %v found", tID)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	taskCopy := *taskToStop
	taskCopy.State = task.Completed
	api.Worker.AddTask(taskCopy)

	api.Logger.Info("Added task %v to stop container %v\n", taskToStop.ID, taskToStop.ContainerID)
	w.WriteHeader(http.StatusNoContent)
}

func (api *Api) StatsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(api.Worker.Stats)
}
