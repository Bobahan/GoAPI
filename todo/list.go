package todo

import (
	"sync"
)

// list = {
//   tasks: {
//     DoHW: {
//       Title
//       Description
//       Completed
//       CreatedAt
//       UpdatedAt
//     }
//   }
// }

type List struct {
	tasks Tasks
	mu    sync.RWMutex
}

type Tasks map[string]*Task

func NewList() *List {
	return &List{
		tasks: make(Tasks),
	}
}

func (l *List) AddTask(task *Task) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.tasks[task.Title]; ok {
		return ErrTaskAlreadyExists
	}

	l.tasks[task.Title] = task

	return nil
}

func (l *List) DeleteTask(title string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	_, ok := l.tasks[title]
	if !ok {
		return ErrTaskNotFound
	}

	delete(l.tasks, title)

	return nil
}

func (l *List) ToggleTask(title string, completed bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	task, ok := l.tasks[title]

	if !ok {
		return ErrTaskNotFound
	}

	task.ToggleComplete(completed)

	return nil
}

func (l *List) GetTask(title string) (*Task, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	task, ok := l.tasks[title]
	if !ok {
		return &Task{}, ErrTaskNotFound
	}

	//--------- DeleteTask goroutine can squeeze in here and before GetTask return task, DeleteTask at this time can delete task
	return task, nil
}

func (l *List) GetTasks() Tasks {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.tasks
}

func (l *List) GetUncompletedTasks() Tasks {
	l.mu.RLock()
	defer l.mu.RUnlock()

	uncompletedTasks := make(Tasks)

	for title, task := range l.tasks {
		if !task.Completed {
			uncompletedTasks[title] = task
		}
	}

	return uncompletedTasks
}
