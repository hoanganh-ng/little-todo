package todo

import "fmt"

type ID struct {
	value int64
}

func NewID(value int64) ID {
	return ID{value: value}
}

func (id ID) Int64() int64 {
	return id.value
}

func (id ID) String() string {
	return fmt.Sprintf("%d", id.value)
}
