package main

import (
	"fmt"
	"strings"
)

type Queue[T any] struct {
	data []T
}

func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{}
}

func (d *Queue[T]) Append(v T) {
	d.data = append(d.data, v)
}

func (d *Queue[T]) Iter() chan T {
	ch := make(chan T)

	go func() {
		for _, v := range d.data {
			ch <- v
		}

		close(ch)
	}()

	return ch
}

func (d *Queue[T]) String() string {
	builder := new(strings.Builder)

	builder.WriteString("[")
	for i, v := range d.data {
		if i > 0 {
			builder.WriteString(", ")
		}

		builder.WriteString(fmt.Sprintf("%v", v))
	}
	builder.WriteString("]")

	return builder.String()
}
