package manager

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/praaatik/tesseract/task"
	"net/http"
	"strings"
	"time"
)

// StartTaskHandler will handle the start task request from the end user
func (api *Api) StartTaskHandler(w http.ResponseWriter, r *http.Request) {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	api.Logger.Debug(fmt.Sprintf("manager: StartTaskHandler reached with data - %v\n", d))

	te := task.Event{}
	err := d.Decode(&te)
	if err != nil {
		var msg = fmt.Sprintf("manager: Error unmarshalling body: %v\n", err)
		api.Logger.Error(msg)
		w.WriteHeader(http.StatusBadRequest)
		e := ErrResponse{
			HTTPStatusCode: http.StatusBadRequest,
			Message:        msg,
		}
		json.NewEncoder(w).Encode(e)
		return
	}
	api.Manager.AddTask(te)
	api.Logger.Info(fmt.Sprintf("manager: Added task %v\n", te.Task.ID))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(te.Task)

	return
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

	taskToStop, ok := api.Manager.TaskDb[tID]
	if !ok {
		api.Logger.Error("No task with ID %v found", tID)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	te := task.Event{
		ID:        uuid.New(),
		State:     task.Completed,
		Timestamp: time.Now(),
	}
	taskCopy := *taskToStop
	taskCopy.State = task.Completed
	te.Task = taskCopy
	api.Manager.AddTask(te)

	api.Logger.Info("Added task event %v to stop task %v\n", te.ID, taskToStop.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (api *Api) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(api.Manager.GetTasks())
}
