package store

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"testing"
	"time"

	"github.com/englandrecoil/go-ecom-tech/internal/models"
)

func newTestStore() *Store {
	return &Store{
		tasks:  make(map[int]models.Task),
		nextID: 0,
	}
}
func TestCreateTask(t *testing.T) {
	store := newTestStore()

	tests := map[string]struct {
		task       models.CreateOrUpdateTaskReqParams
		expectedID int
	}{
		"correct_created_task": {
			task: models.CreateOrUpdateTaskReqParams{
				Title:       "Task1",
				Description: "Description2",
				IsDone:      false,
			},
			expectedID: 0,
		},
		"correct_next_id_increment": {
			task: models.CreateOrUpdateTaskReqParams{
				Title:       "Task2",
				Description: "Description3",
				IsDone:      false,
			},
			expectedID: 1,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			task, err := store.Create(ctx, tc.task)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if task.ID != tc.expectedID {
				t.Fatalf("expected id for created task == %d, got: %d", tc.expectedID, task.ID)
			}
			if task.Title != tc.task.Title || task.Description != tc.task.Description || task.IsDone != tc.task.IsDone {
				t.Fatalf("expected to be created task: %v, got: %v", tc.task, task)
			}
		})
	}
}

func TestCreateTaskConcurrently(t *testing.T) {
	store := newTestStore()

	errCh := make(chan error, 2)
	wg := sync.WaitGroup{}
	wg.Add(2)
	ctx := context.Background()

	go func() {
		_, err := store.Create(ctx, models.CreateOrUpdateTaskReqParams{
			Title:       "Task1",
			Description: "Description1",
			IsDone:      false,
		})
		errCh <- err
		wg.Done()
	}()

	go func() {
		_, err := store.Create(ctx, models.CreateOrUpdateTaskReqParams{
			Title:       "Task2",
			Description: "Description2",
			IsDone:      false,
		})
		errCh <- err
		wg.Done()
	}()

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			t.Fatalf("create_task_concurrently: expected no error, got: %v", err)
		}
	}
	if len(store.tasks) != 2 {
		t.Fatalf("create_task_concurrently: expected len(store.tasks) == 2, got: %v", len(store.tasks))
	}
}

func TestDeleteTask(t *testing.T) {
	store := newTestStore()
	ctx := context.Background()
	tests := map[string]struct {
		id      int
		wantErr bool
	}{
		"successful_task_delete":   {id: 0, wantErr: false},
		"unsuccessful_task_delete": {id: 99, wantErr: true},
	}

	_, err := store.Create(ctx, models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("delete_task: expected no error, got: %v", err)
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			err := store.Delete(ctx, tc.id)
			if tc.wantErr == false && err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if tc.wantErr == true && err == nil {
				t.Fatalf("expected error, got none")
			}
		})
	}
}

func TestGetTask(t *testing.T) {
	store := newTestStore()

	tests := map[string]struct {
		id           int
		expectedTask models.Task
		exists       bool
	}{
		"task_exists": {
			id: 0,
			expectedTask: models.Task{
				Title:       "Task1",
				Description: "Description1",
				IsDone:      false,
			},
			exists: true,
		},
		"task_doesnt_exist": {id: 99, expectedTask: models.Task{}, exists: false},
	}

	ctx := context.Background()
	_, err := store.Create(ctx, models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("get_task: expected no error, got: %v", err)
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			task, exists, err := store.GetByID(ctx, tc.id)
			if err != nil {
				t.Fatal(err)
			}
			if exists != tc.exists {
				t.Fatalf("expected task existence to be: %v, got: %v", tc.exists, exists)
			}
			if task != tc.expectedTask {
				t.Fatalf("expected task to be equal to: %v, got: %v", tc.expectedTask, task)
			}
		})
	}

}

func TestGetAllTasks(t *testing.T) {
	store := newTestStore()
	ctx := context.Background()
	for i := range 10 {
		_, err := store.Create(ctx, models.CreateOrUpdateTaskReqParams{
			Title:       fmt.Sprintf("Task %d", i),
			Description: fmt.Sprintf("Description %d", i),
			IsDone:      i%2 == 0,
		})
		if err != nil {
			t.Fatalf("get_all_tasks: expected no error, got: %v", err)
		}
	}

	t.Run("get_all_existing_tasks", func(t *testing.T) {
		tasks, err := store.GetAll(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(tasks) != 10 {
			t.Fatalf("expected len(tasks) == 10, got: %d", len(tasks))
		}
	})
}

func TestUpdateTask(t *testing.T) {
	store := newTestStore()
	ctx := context.Background()
	_, err := store.Create(ctx, models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("update_task: expected no error, got: %v", err)
	}

	updatedTask := models.CreateOrUpdateTaskReqParams{
		Title:       "Updated Title",
		Description: "Updated Description",
		IsDone:      true,
	}

	t.Run("update_existing_task", func(t *testing.T) {
		newTask, err := store.Update(ctx, 0, updatedTask)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if newTask.ID != 0 {
			t.Fatalf("expected id to remain 0, got: %d", newTask.ID)
		}
		if newTask.Title != updatedTask.Title || newTask.Description != updatedTask.Description || newTask.IsDone != updatedTask.IsDone {
			t.Fatalf("updated task fields mismatch: want=%v got=%v", updatedTask, newTask)
		}

		storedTask, ok, err := store.GetByID(ctx, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("expected task to exist after update")
		}
		if storedTask != newTask {
			t.Fatalf("stored task does not match updated task: want=%v got=%v", newTask, storedTask)
		}
	})

	t.Run("update_non_existing_task", func(t *testing.T) {
		_, err := store.Update(ctx, 109, updatedTask)
		if err == nil {
			t.Fatal("expected err, got none")
		}

		_, ok, err := store.GetByID(ctx, 109)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			t.Fatalf("expected no task at id 109 after failed update")
		}
	})
}

func TestPatchTask(t *testing.T) {
	store := NewStore()
	ctx := context.Background()
	oldTask, err := store.Create(ctx, models.CreateOrUpdateTaskReqParams{
		Title:       "Task1",
		Description: "Description1",
		IsDone:      false,
	})
	if err != nil {
		t.Fatalf("patch_task: expected no error, got: %v", err)
	}

	t.Run("patch_existing_task", func(t *testing.T) {
		isDone := true
		updatedTask, err := store.Patch(ctx, 0, models.PatchTaskReqParams{Title: nil, Description: nil, IsDone: &isDone})
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if oldTask.Title != updatedTask.Title || oldTask.Description != updatedTask.Description {
			t.Fatalf("patched task Title and Description fields mismatch: want=%v got=%v", oldTask, updatedTask)
		}
		if oldTask.IsDone == updatedTask.IsDone {
			t.Fatalf("patched task IsDone field mismatch: want isDone == %v got: %v", isDone, updatedTask.IsDone)
		}
		if updatedTask.ID != 0 {
			t.Fatalf("expected id to remain 0, got: %d", oldTask.ID)
		}

		storedTask, ok, err := store.GetByID(ctx, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("expected task to exist after update")
		}
		if storedTask != updatedTask {
			t.Fatalf("stored task does not match updated task: want=%v got=%v", oldTask, storedTask)
		}
	})

	t.Run("patch_non_existing_task", func(t *testing.T) {
		_, err := store.Patch(ctx, 109, models.PatchTaskReqParams{})
		if err == nil {
			t.Fatal("expected err, got none")
		}

		_, ok, err := store.GetByID(ctx, 109)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			t.Fatalf("expected no task at id 109 after failed patch")
		}

	})

}

func TestCreateWithTimeout(t *testing.T) {
	store := newTestStore()

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	time.Sleep(2 * time.Nanosecond)

	_, err := store.Create(ctx, models.CreateOrUpdateTaskReqParams{
		Title:       "Task Timeout",
		Description: "Should fail",
		IsDone:      false,
	})

	if err == nil {
		t.Fatal("expected error due to context timeout, got nil")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got: %v", err)
	}
	log.Println(store.tasks)
}
