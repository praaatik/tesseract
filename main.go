package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/praaatik/tesseract/logger"
	"github.com/praaatik/tesseract/manager"
	"github.com/praaatik/tesseract/task"
	"github.com/praaatik/tesseract/worker"
)

func main() {
	host := os.Getenv("CUBE_HOST")
	port, _ := strconv.Atoi(os.Getenv("CUBE_PORT"))

	logLevelStr := flag.String("loglevel", "INFO", "Set logging level (DEBUG, INFO, WARN, ERROR)")
	flag.Parse()

	logLevel, err := logger.ParseLevel(*logLevelStr)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid log level %q, defaulting to INFO: %v\n", *logLevelStr, err)
		logLevel = logger.INFO
	}

	logger := logger.NewLogger("main: ", logLevel)

	w := worker.Worker{
		TaskQueue: queue.New(),
		TaskDb:    make(map[uuid.UUID]*task.Task),
		Logger:    logger,
	}

	api := worker.Api{
		Address: host,
		Port:    port,
		Worker:  &w,
		Logger:  logger,
	}

	go runTasks(&w)
	go w.CollectStats()
	go api.Start()

	workers := []string{fmt.Sprintf("%s:%d", host, port)}
	m := manager.New(workers)

	for i := 0; i < 3; i++ {
		t := task.Task{
			ID:    uuid.New(),
			Name:  fmt.Sprintf("test-container-%d", i),
			State: task.Scheduled,
			Image: "strm/helloworld-http",
		}
		te := task.Event{
			ID:    uuid.New(),
			State: task.Running,
			Task:  t,
		}
		m.AddTask(te)
		m.SendWork()
	}

	go func() {
		for {
			m.Logger.Info("[Manager] Updating tasks from %d workers\n", len(m.Workers))
			m.UpdateTasks()
			time.Sleep(15 * time.Second)
		}
	}()

	for {
		for _, t := range m.TaskDb {
			m.Logger.Info("[Manager] Task: id: %s, state: %d\n", t.ID, t.State)
			time.Sleep(15 * time.Second)
		}
	}
}

func runTasks(w *worker.Worker) {
	for {
		if w.TaskQueue.Len() != 0 {
			result := w.RunTask()
			if result.Error != nil {
				w.Logger.Error("Error running task: %v\n", result.Error)
			}
		} else {
			w.Logger.Info("No tasks to process currently.\n")
		}
		w.Logger.Info("Sleeping for 10 seconds.")
		time.Sleep(10 * time.Second)
	}
}
