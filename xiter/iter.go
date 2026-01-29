package xiter

import (
	"iter"
)

type KV[K, V any] struct {
	Key   K
	Value V
}

func (kv KV[K, V]) GetKey() K {
	return kv.Key
}

func (kv KV[K, V]) GetValue() V {
	return kv.Value
}

type Operator[T, R any] func(it iter.Seq[T]) R
type Mapper[T, R any] func(val T) R
type Predicate[T any] Mapper[T, bool]
type Visitor[T any] func(val T)

func FromSeq2[K, V any](it iter.Seq2[K, V]) iter.Seq[KV[K, V]] {
	return func(yield func(KV[K, V]) bool) {
		for key, val := range it {
			if !yield(KV[K, V]{key, val}) {
				break
			}
		}
	}
}

func Pop[T any](it iter.Seq[T]) (T, bool) {
	for val := range it {
		return val, true
	}

	var empty T
	return empty, false
}

func Fold[T, R any](fold func(acc R, val T) R) Operator[T, R] {
	return func(it iter.Seq[T]) R {
		var acc R

		for val := range it {
			acc = fold(acc, val)
		}

		return acc
	}
}

func Take[T any](n int) Operator[T, iter.Seq[T]] {
	return func(it iter.Seq[T]) iter.Seq[T] {
		return func(yield func(T) bool) {
			n := n
			for val := range it {
				if !yield(val) {
					break
				}

				n--
				if n == 0 {
					break
				}
			}
		}
	}
}

func Skip[T any](n int) Operator[T, iter.Seq[T]] {
	return func(it iter.Seq[T]) iter.Seq[T] {
		return func(yield func(T) bool) {
			n := n
			for range it {
				n--
				if n == 0 {
					break
				}
			}

			for val := range it {
				if !yield(val) {
					break
				}
			}
		}
	}
}

func Map[T, R any](mapper Mapper[T, R]) Operator[T, iter.Seq[R]] {
	return func(it iter.Seq[T]) iter.Seq[R] {
		return func(yield func(R) bool) {
			for val := range it {
				if !yield(mapper(val)) {
					break
				}
			}
		}
	}
}

func Filter[T any](filter Predicate[T]) Operator[T, iter.Seq[T]] {
	return func(it iter.Seq[T]) iter.Seq[T] {
		return func(yield func(T) bool) {
			for val := range it {
				if !filter(val) {
					continue
				}
				if !yield(val) {
					break
				}
			}
		}
	}
}

func Enumerate[T any]() Operator[T, iter.Seq[KV[int, T]]] {
	return func(it iter.Seq[T]) iter.Seq[KV[int, T]] {
		return func(yield func(KV[int, T]) bool) {
			c := 0
			for val := range it {
				if !yield(KV[int, T]{c, val}) {
					break
				}
				c++
			}
		}
	}
}

func Each[T any](visitor Visitor[T]) Operator[T, iter.Seq[T]] {
	return func(it iter.Seq[T]) iter.Seq[T] {
		return func(yield func(T) bool) {
			for val := range it {
				visitor(val)
				if !yield(val) {
					break
				}
			}
		}
	}
}

func Pipe2[T1, T2, R any](
	op1 Operator[T1, iter.Seq[T2]],
	op2 Operator[T2, R],
) Operator[T1, R] {
	return func(it iter.Seq[T1]) R {
		return op2(op1(it))
	}
}

func Pipe3[T1, T2, T3, R any](
	op1 Operator[T1, iter.Seq[T2]],
	op2 Operator[T2, iter.Seq[T3]],
	op3 Operator[T3, R],
) Operator[T1, R] {
	return func(it iter.Seq[T1]) R {
		return op3(op2(op1(it)))
	}
}

func Pipe4[T1, T2, T3, T4, R any](
	op1 Operator[T1, iter.Seq[T2]],
	op2 Operator[T2, iter.Seq[T3]],
	op3 Operator[T3, iter.Seq[T4]],
	op4 Operator[T4, R],
) Operator[T1, R] {
	return func(it iter.Seq[T1]) R {
		return op4(op3(op2(op1(it))))
	}
}

func Pipe5[T1, T2, T3, T4, T5, R any](
	op1 Operator[T1, iter.Seq[T2]],
	op2 Operator[T2, iter.Seq[T3]],
	op3 Operator[T3, iter.Seq[T4]],
	op4 Operator[T4, iter.Seq[T5]],
	op5 Operator[T5, R],
) Operator[T1, R] {
	return func(it iter.Seq[T1]) R {
		return op5(op4(op3(op2(op1(it)))))
	}
}

func Pipe6[T1, T2, T3, T4, T5, T6, R any](
	op1 Operator[T1, iter.Seq[T2]],
	op2 Operator[T2, iter.Seq[T3]],
	op3 Operator[T3, iter.Seq[T4]],
	op4 Operator[T4, iter.Seq[T5]],
	op5 Operator[T5, iter.Seq[T6]],
	op6 Operator[T6, R],
) Operator[T1, R] {
	return func(it iter.Seq[T1]) R {
		return op6(op5(op4(op3(op2(op1(it))))))
	}
}
