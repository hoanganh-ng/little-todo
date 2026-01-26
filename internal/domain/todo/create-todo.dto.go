package todo

type CreateTodoRequest struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
}

type CreateTodoResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}
