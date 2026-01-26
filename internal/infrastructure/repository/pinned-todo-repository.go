package repository

import (
	"github.com/hoanganh-ng/little-todo/internal/domain/todo"
)

type PinnedTodoRepository struct {
}

func (r PinnedTodoRepository) Save(todo todo.Todo) error {
	return nil
}

func (r PinnedTodoRepository) FindMany(filter todo.FindManyTodosFilter) ([]todo.Todo, error) {
	return []todo.Todo{}, nil
}
