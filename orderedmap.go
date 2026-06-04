// Package orderedmap
package orderedmap

import "container/list"

type OrderedMap[K comparable, V any] struct {
	pairs map[K]*pair[K, V]
	list  *list.List
}

type pair[K comparable, V any] struct {
	key     K
	value   V
	element *list.Element
}

func New[K comparable, V any]() *OrderedMap[K, V] {
	return &OrderedMap[K, V]{
		pairs: make(map[K]*pair[K, V], 0),
		list:  list.New(),
	}
}

func (o *OrderedMap[K, V]) Len() int {
	return len(o.pairs)
}

func (o *OrderedMap[K, V]) Get(key K) (V, bool) {
	if pair, ok := o.pairs[key]; ok {
		return pair.value, true
	}

	var zero V

	return zero, false
}

func (o *OrderedMap[K, V]) Set(key K, value V) {
	if pair, ok := o.pairs[key]; ok {
		pair.value = value
		o.list.MoveToBack(pair.element)

		return
	}

	pair := &pair[K, V]{key: key, value: value, element: nil}
	pair.element = o.list.PushBack(pair)
	o.pairs[key] = pair
}

func (o *OrderedMap[K, V]) Delete(key K) {
	if pair, ok := o.pairs[key]; ok {
		o.list.Remove(pair.element)
		delete(o.pairs, key)
	}
}

func (o *OrderedMap[K, V]) Newest() (K, V, bool) {
	elem := o.list.Back()
	if elem != nil {
		p := elem.Value.(*pair[K, V])

		return p.key, p.value, true
	}

	var zeroK K

	var zeroV V

	return zeroK, zeroV, false
}

func (o *OrderedMap[K, V]) Oldest() (K, V, bool) {
	elem := o.list.Front()
	if elem != nil {
		p := elem.Value.(*pair[K, V])

		return p.key, p.value, true
	}

	var zeroK K

	var zeroV V

	return zeroK, zeroV, false
}

func (o *OrderedMap[K, V]) MoveToFront(key K) {
	if pair, ok := o.pairs[key]; ok {
		o.list.MoveToFront(pair.element)
	}
}

func (o *OrderedMap[K, V]) MoveToBack(key K) {
	if pair, ok := o.pairs[key]; ok {
		o.list.MoveToBack(pair.element)
	}
}
