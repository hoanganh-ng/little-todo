package todo

import "github.com/hoanganh-ng/little-todo/internal/domain/common"

type FindManyTodosFilter struct {
	Limit     int
	Offset    int
	Done      *bool
	DateRange *common.DateRange
}

type TodoRepository interface {
	Save(todo Todo) error
	FindMany(filter FindManyTodosFilter) ([]Todo, error)
}
