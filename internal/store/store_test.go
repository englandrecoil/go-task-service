package store

import (
	"sync"
	"testing"

	"github.com/englandrecoil/go-ecom-tech/internal/handlers"
	"github.com/englandrecoil/go-ecom-tech/internal/models"
)

func TestCreateTask(t *testing.T) {
	store := Store{
		tasks:  make(map[int]models.Task),
		mu:     sync.RWMutex{},
		nextID: 0,
	}

	tests := map[string]struct {
		task       handlers.CreateTaskRequestParams
		expectedID int
	}{
		"task_not_exist": {
			task: handlers.CreateTaskRequestParams{
				Title:       "Task1",
				Description: "Description2",
				IsDone:      false,
			},
			expectedID: 0,
		},
		"correct_next_id_increment": {
			task: handlers.CreateTaskRequestParams{
				Title:       "Task2",
				Description: "Description3",
				IsDone:      false,
			},
			expectedID: 1,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			task, err := store.Create(tc.task)
			if err != nil {
				t.Fatalf("%s: expected no error, got: %v", name, err)
			}
			if task.ID != tc.expectedID {
				t.Fatalf("%s: expected id for created task equals to: %d, got: %d", name, tc.expectedID, task.ID)
			}
		})
	}
}
