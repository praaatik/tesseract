// Manager responsibilities:
// 1. Accept requests from users to start and stop tasks
// 2. Schedule tasks onto worker machines
// 3. Keep track of tasks, their states, and the machine on which they run

package manager

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/praaatik/tesseract/logger"
	"github.com/praaatik/tesseract/task"
	"github.com/praaatik/tesseract/worker"
)

type Manager struct {
	// Pending is a queue having the Task which are in the pending state of their lifecycle.
	Pending queue.Queue

	// TaskDb stores the tasks
	TaskDb map[uuid.UUID]*task.Task

	// EventDb stores the events
	EventDb map[uuid.UUID]*task.Event

	// Workers will keep a track of all the workers which are currently running Tasks.
	Workers []string

	// TODO: check the use of WorkerTaskMap, not entirely sure yet
	WorkerTaskMap map[string][]uuid.UUID

	// TODO: check the use of TaskWorkerMap , not entirely sure yet
	TaskWorkerMap map[uuid.UUID]string
	Logger        *logger.Logger
	LastWorker    int
}

// SelectWorker selects a new worker for task scheduling.
// Currently implementing a simple round-robin algorithm which resets to 0 once the final Worker has been selected.
func (m *Manager) SelectWorker() string {
	m.Logger.Info("Selecting worker for task scheduling")

	var newWorker int
	if newWorker < m.LastWorker {
		newWorker = m.LastWorker + 1
		m.LastWorker += 1
	} else {
		m.Logger.Info("Resetting the SelectWorker counter to 0")
		newWorker = 0
		m.LastWorker = 0
	}

	return m.Workers[newWorker]
}

func (m *Manager) updateTasks() {
	m.Logger.Info("Updating task states")

	for _, worker := range m.Workers {
		m.Logger.Info("Checking worker %v for task updates - ", worker)
		url := fmt.Sprintf("http://%s/tasks", worker)
		response, err := http.Get(url)
		if err != nil {
			m.Logger.Error("Error connecting to the %v: %v\n", worker, err)
		}

		if response.StatusCode != http.StatusOK {
			m.Logger.Error("Error sending request: %v\n", err)
		}
		d := json.NewDecoder(response.Body)
		var tasks []*task.Task
		err = d.Decode(&tasks)
		if err != nil {
			m.Logger.Error("Error unmarshalling tasks: %s\n", err.Error())
		}

		for _, task := range tasks {
			m.Logger.Info("Updating task %v\n", task.ID)
			_, ok := m.TaskDb[task.ID]
			if !ok {
				m.Logger.Error("Task with ID %d not found\n", task.ID)
			}
			m.TaskDb[task.ID].StartTime = task.StartTime
			m.TaskDb[task.ID].FinishTime = task.FinishTime
			m.TaskDb[task.ID].ContainerID = task.ContainerID
		}
	}
}

func (m *Manager) SendWork() {
	m.Logger.Info("Sending work to workers")

	// check for tasks in the Pending queue
	if m.Pending.Len() > 0 {
		selectedWorker := m.SelectWorker()

		// check if there are any items on the Pending queue, get them if present
		e := m.Pending.Dequeue()
		te := e.(task.Event)

		// task which is to be scheduled
		t := te.Task

		m.Logger.Info("Removed task %v off the pending queue\n", t)

		// add task to Manager's EventDb
		m.EventDb[te.ID] = &te

		m.WorkerTaskMap[selectedWorker] = append(m.WorkerTaskMap[selectedWorker], te.Task.ID)
		m.TaskWorkerMap[t.ID] = selectedWorker

		t.State = task.Scheduled // move the Task in a Scheduled state
		m.TaskDb[t.ID] = &t

		// encode the Task to JSON to send to the Worker using the API
		data, err := json.Marshal(te)
		if err != nil {
			m.Logger.Error("Unable to marshal task object: %v.\n", t)
		}
		m.Logger.Info(string(data))

		url := fmt.Sprintf("http://%s/tasks", selectedWorker)
		response, err := http.Post(url, "application/json", bytes.NewBuffer(data))
		if err != nil {
			m.Logger.Error("Error connecting to %v: %v\n", selectedWorker, err)
			m.Pending.Enqueue(te)
			return
		}

		d := json.NewDecoder(response.Body)
		if response.StatusCode != http.StatusCreated {
			e := worker.ErrResponse{}

			err := d.Decode(&e)
			if err != nil {
				m.Logger.Error("Error decoding response: %s\n", err.Error())
				return
			}
			m.Logger.Error("Response error (%d): %s\n", e.HTTPStatusCode, e.Message)
			return
		}

		t = task.Task{}
		err = d.Decode(&t)
		if err != nil {
			m.Logger.Error("Error decoding response: %s\n", err.Error())
			return
		}
		m.Logger.Info("%#v\n", t)
	} else {
		m.Logger.Info("No work in the queue")
	}
}

func (m *Manager) AddTask(te task.Event) {
	m.Pending.Enqueue(te)
}

func New(workers []string) *Manager {
	taskDb := make(map[uuid.UUID]*task.Task)
	eventDb := make(map[uuid.UUID]*task.Event)
	workerTaskMap := make(map[string][]uuid.UUID)
	taskWorkerMap := make(map[uuid.UUID]string)
	for worker := range workers {
		workerTaskMap[workers[worker]] = []uuid.UUID{}
	}

	return &Manager{
		Pending:       *queue.New(),
		Workers:       workers,
		TaskDb:        taskDb,
		EventDb:       eventDb,
		WorkerTaskMap: workerTaskMap,
		TaskWorkerMap: taskWorkerMap,
		Logger:        logger.NewLogger("manager: ", 1),
	}
}

func (m *Manager) GetTasks() []*task.Task {
	tasks := []*task.Task{}
	for _, t := range m.TaskDb {
		tasks = append(tasks, t)
	}
	return tasks
}

func (m *Manager) UpdateTasks() {
	for {
		m.Logger.Info("[Manager] Updating tasks from %d workers\n", len(m.Workers))
		m.updateTasks()
		time.Sleep(15 * time.Second)
	}
}

func (m *Manager) ProcessTasks() {
	for {
		m.Logger.Info("Processing the tasks in the queue")
		m.SendWork()
		m.Logger.Debug("Sleeping for 10 seconds")
		time.Sleep(10 * time.Second)
	}
}
