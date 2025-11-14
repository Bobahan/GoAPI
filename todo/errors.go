package todo

import "errors"

var ErrTaskNotFound = errors.New("the task is not found")
var ErrTaskAlreadyExists = errors.New("the task is already exists")
