package todo

import "time"

type Task struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

func (t *Task) ToggleComplete(completed bool) {
	completedTime := time.Now()

	t.Completed = completed
	t.UpdatedAt = &completedTime
}

func NewTask(title, description string) *Task {
	return &Task{
		Title:       title,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
		UpdatedAt:   nil,
	}
}
