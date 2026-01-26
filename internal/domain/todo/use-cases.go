package todo

type TodoUseCases struct {
	repo TodoRepository
}

func NewTodoUseCases(repo TodoRepository) TodoUseCases {
	return TodoUseCases{
		repo: repo,
	}
}

func (uc TodoUseCases) CreateTodo(args CreateTodoRequest) CreateTodoResponse {
	var (
		err  error
		resp = CreateTodoResponse{}
	)
	todoID := NewID(args.ID)
	todo := NewBasicTodo(todoID, args.Content)
	err = uc.repo.Save(todo)
	if err != nil {
		resp.OK = false
		resp.Message = err.Error()
	} else {
		resp.OK = true
	}
	return resp
}
