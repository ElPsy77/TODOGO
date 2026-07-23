package todo

import (
	"time"
)

type Task struct {
	Title     string
	Text      string
	Completed bool

	CreatedAt  time.Time
	CompleteAt *time.Time
}

func NewTask(title string, text string) Task {
	return Task{
		Title: title,
		Text:  text,

		Completed:  false,
		CreatedAt:  time.Now(),
		CompleteAt: nil,
	}
}

func (t *Task) Complete() {
	t.Completed = true

	timeNow := time.Now()
	t.CompleteAt = &timeNow
}

func (t *Task) Uncomplete() {
	t.Completed = false
	t.CompleteAt = nil
}
