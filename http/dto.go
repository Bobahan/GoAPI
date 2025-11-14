package http

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/k0kubun/pp"
)

type TaskDto struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (t TaskDto) Validation() error {
	if t.Title == "" && t.Description == "" {
		return errors.New("title and description are empty")
	}

	if t.Title == "" {
		return errors.New("title is empty")
	}

	if t.Description == "" {
		return errors.New("description is empty")
	}

	return nil
}

type ResponseDto struct {
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *ResponseDto) SetMessage(message string) {
	r.Message = message
	r.CreatedAt = time.Now()

	pp.Println(message)
}

func (r ResponseDto) ToString() string {
	b, _ := json.Marshal(r)

	return string(b)
}

type CompleteTaskDto struct {
	Completed bool `json:"completed"`
}
