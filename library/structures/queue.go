package structures

type Queue[T any] struct {
	queue []T
}

func (q *Queue[T]) Length() int {
	return len(q.queue)
}

func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{
		queue: make([]T, 0),
	}
}

func (q *Queue[T]) Push(value T) {
	q.queue = append(q.queue, value)
}

func (q *Queue[T]) Pop() T {
	value := q.queue[0]
	q.queue = q.queue[1:]

	return value
}
