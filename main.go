package main

import (
	"flag"
	"fmt"
	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/praaatik/tesseract/logger"
	"github.com/praaatik/tesseract/manager"
	"github.com/praaatik/tesseract/task"
	"github.com/praaatik/tesseract/worker"
	"os"
)

func main() {
	//host := os.Getenv("CUBE_HOST")
	//port, _ := strconv.Atoi(os.Getenv("CUBE_PORT"))

	//workerHost := os.Getenv("CUBE_WORKER_HOST")
	workerHost := "localhost"
	//workerPort, _ := strconv.Atoi(os.Getenv("CUBE_WORKER_PORT"))
	workerPort := 5555

	//managerHost := os.Getenv("CUBE_MANAGER_HOST")
	managerHost := "localhost"
	managerPort := 5556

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

	workerApi := worker.Api{
		Address: workerHost,
		Port:    workerPort,
		Worker:  &w,
		Logger:  logger,
	}

	go w.RunTasks() // refactor to use the RunTasks from worker.go
	go w.CollectStats()
	go workerApi.Start()

	workers := []string{fmt.Sprintf("%s:%d", workerHost, workerPort)}
	m := manager.New(workers)
	managerApi := manager.Api{
		Address: managerHost,
		Port:    managerPort,
		Manager: m,
		Logger:  logger,
	}

	go m.UpdateTasks()  // refactor to use UpdateTasks from the manager.go file
	go m.ProcessTasks() // refactor to use ProcessTasks from the manager.go file. Loop endlessly instead of hardcoding

	managerApi.Start()
}
