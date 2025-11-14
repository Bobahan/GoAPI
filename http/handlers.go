package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"rest_api_topic/todo"

	"github.com/gorilla/mux"
	"github.com/k0kubun/pp"
)

type HttpHandlers struct {
	list *todo.List
}

func NewHttpHandlers(list *todo.List) *HttpHandlers {
	return &HttpHandlers{
		list: list,
	}
}

/* endpoint:/tasks, method:POST, payload:JSON */
func (h *HttpHandlers) HandleCreateTask(res http.ResponseWriter, req *http.Request) {
	b, err := io.ReadAll(req.Body)

	var response ResponseDto

	if err != nil {
		response.SetMessage("Failed to read request")
		http.Error(res, response.ToString(), http.StatusInternalServerError)
		return
	}

	var taskDto TaskDto

	if err := json.Unmarshal(b, &taskDto); err != nil {
		response.SetMessage("Failed to parse JSON")
		http.Error(res, response.ToString(), http.StatusBadRequest)
		return
	}

	if err := taskDto.Validation(); err != nil {
		response.SetMessage(err.Error())
		http.Error(res, response.ToString(), http.StatusBadRequest)
		return
	}

	task := todo.NewTask(taskDto.Title, taskDto.Description)

	if err := h.list.AddTask(task); err != nil {
		response.SetMessage(err.Error())

		if errors.Is(err, todo.ErrTaskAlreadyExists) {
			http.Error(res, response.ToString(), http.StatusConflict)
		} else {
			http.Error(res, response.ToString(), http.StatusInternalServerError)
		}

		return
	}

	response.SetMessage("Task was successfully created")

	data, err := json.Marshal(response)

	if err != nil {
		response.SetMessage("Failed to prepare data to JSON")
		http.Error(res, response.ToString(), http.StatusBadRequest)
		return
	}

	if _, err := res.Write([]byte(data)); err != nil {
		pp.Println("Failed to send response")
		return
	}
}

/* endpoint:/tasks/{title}, method:GET */
func (h *HttpHandlers) HandleGetTask(res http.ResponseWriter, req *http.Request) {
	value := mux.Vars(req)["title"]

	task, err := h.list.GetTask(value)

	var response ResponseDto

	if err != nil {
		response.SetMessage(err.Error())

		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(res, response.ToString(), http.StatusNotFound)
		} else {
			http.Error(res, response.ToString(), http.StatusInternalServerError)
		}

		return
	}

	b, err := json.Marshal(task)

	if err != nil {
		response.SetMessage("Failed to prepare data to JSON")
		http.Error(res, response.ToString(), http.StatusBadRequest)
		return
	}

	if _, err := res.Write(b); err != nil {
		pp.Println("Failed to send response")
		return
	}
}

/* endpoint:/tasks/, method:GET */
func (h *HttpHandlers) HandleGetTasks(res http.ResponseWriter, req *http.Request) {
	tasks := h.list.GetTasks()

	b, err := json.Marshal(tasks)

	var response ResponseDto

	if err != nil {
		response.SetMessage("Failed to prepare data to JSON")
		http.Error(res, response.ToString(), http.StatusBadRequest)
		return
	}

	if _, err := res.Write(b); err != nil {
		pp.Println("Failed to send response")
		return
	}
}

/* endpoint:/tasks?completed=false, method:GET */
func (h *HttpHandlers) HandleGetUncompletedTasks(res http.ResponseWriter, req *http.Request) {
	uncompletedTasks := h.list.GetUncompletedTasks()

	b, err := json.Marshal(uncompletedTasks)

	var response ResponseDto

	if err != nil {
		response.SetMessage("Failed to prepare data to JSON")
		http.Error(res, response.ToString(), http.StatusBadRequest)
		return
	}

	if _, err := res.Write(b); err != nil {
		pp.Println("Failed to send response")
		return
	}
}

/* endpoint: /tasks/{title}, method:PATCH, payload:JSON */
func (h *HttpHandlers) HandleCompleteTask(res http.ResponseWriter, req *http.Request) {
	b, err := io.ReadAll(req.Body)

	var response ResponseDto

	if err != nil {
		response.SetMessage("Failed to read request")
		http.Error(res, response.ToString(), http.StatusInternalServerError)
		return
	}

	var completedTask CompleteTaskDto

	if err := json.Unmarshal(b, &completedTask); err != nil {
		response.SetMessage("Failed to parse JSON")
		http.Error(res, response.ToString(), http.StatusBadRequest)
		return
	}

	value := mux.Vars(req)["title"]

	if err := h.list.ToggleTask(value, completedTask.Completed); err != nil {
		response.SetMessage(err.Error())

		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(res, response.ToString(), http.StatusNotFound)
		} else {
			http.Error(res, response.ToString(), http.StatusInternalServerError)
		}

		return
	}
}

/* endpoint:/tasks/{title}, method:DELETE */
func (h *HttpHandlers) HandleDeleteTask(res http.ResponseWriter, req *http.Request) {
	value := mux.Vars(req)["title"]

	var response ResponseDto

	if err := h.list.DeleteTask(value); err != nil {
		response.SetMessage(err.Error())

		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(res, response.ToString(), http.StatusNotFound)
		} else {
			http.Error(res, response.ToString(), http.StatusInternalServerError)
		}
	}
}
