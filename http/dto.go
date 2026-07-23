package http

import (
	"encoding/json"
	"errors"
	"time"
)

//DTO --- data transfer object

type CompleteTaskDTO struct {
	Complete bool
}

type TaskDTO struct {
	Title       string
	Description string
}

func (t TaskDTO) ValidateForCreate() error {
	if t.Title == "" {
		return errors.New("пустой заголовок")
	}
	if t.Description == "" {
		return errors.New("пустое описание")
	}

	return nil
}

// нужно сделать конструктор этой структуры
type ErrorDTO struct {
	Message string
	Time    time.Time
}

func NewErrorDTO(msg string) ErrorDTO {
	return ErrorDTO{
		Message: msg,
		Time:    time.Now(),
	}
}

func (e ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "	")
	if err != nil {
		panic(err)
	}

	return string(b)
}
