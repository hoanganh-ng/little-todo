package todo

import "errors"

type Todo interface {
	ID() ID
	Content() string
	Done() bool
}

type BasicTodo struct {
	id      ID
	content string
	done    bool
}

var (
	ErrAlreadyDone = errors.New("todo already done")
)

func NewBasicTodo(id ID, content string) BasicTodo {
	return BasicTodo{
		id:      id,
		content: content,
		done:    false,
	}
}

func (t BasicTodo) ID() ID {
	return t.id
}

func (t BasicTodo) Content() string {
	return t.content
}

func (t BasicTodo) Done() bool {
	return t.done
}

func (t *BasicTodo) MarkDone() error {
	if t.done {
		return ErrAlreadyDone
	}
	t.done = true
	return nil
}
