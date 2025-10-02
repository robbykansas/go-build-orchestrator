package manager

import (
	"fmt"

	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/robbykansas/go-build-orchestrator/task"
)

type Manager struct {
	Pending       queue.Queue
	TaskDb        map[string][]*task.Task
	EventDb       map[string][]*task.TaskEvent
	Workers       []string
	WorkerTaskMap map[string][]uuid.UUID
	TaskWorkerMap map[uuid.UUID]string
}

func (m *Manager) SelectWorker() {
	fmt.Println("select appropriate worker")
}

func (m *Manager) UptadeTask() {
	fmt.Println("update task")
}

func (m *Manager) SendWork() {
	fmt.Println("send Work")
}
