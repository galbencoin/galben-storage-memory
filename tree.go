// Package memory provides an immutable AVL tree for local validation.
// Retaining or restoring a view takes O(1) time. Each edit copies O(log n)
// nodes and shares untouched subtrees with the original view.
// With immutable values, goroutines can read and branch from the same view
// concurrently. Synchronize access to a shared variable when replacing its view.
package memory

import "galben.org/node/internal/storage"

type node[V any] struct {
	key         string
	value       V
	left, right *node[V]
	height      int
}

func New[V any]() storage.View[V] { return (*node[V])(nil) }

func (n *node[V]) Get(k string) (V, bool) {
	for n != nil {
		switch {
		case k < n.key:
			n = n.left
		case k > n.key:
			n = n.right
		default:
			return n.value, true
		}
	}
	var zero V
	return zero, false
}

func (n *node[V]) depth() int {
	if n == nil {
		return 0
	}
	return n.height
}

func (n *node[V]) with(l, r *node[V]) *node[V] {
	return &node[V]{n.key, n.value, l, r, 1 + max(l.depth(), r.depth())}
}

func (n *node[V]) rotateRight() *node[V] {
	l := n.left
	return l.with(l.left, n.with(l.right, n.right))
}
func (n *node[V]) rotateLeft() *node[V] {
	r := n.right
	return r.with(n.with(n.left, r.left), r.right)
}
func (n *node[V]) balance() *node[V] {
	l, r := n.left, n.right
	if l.depth() > r.depth()+1 {
		if l.right.depth() > l.left.depth() {
			n = n.with(l.rotateLeft(), r)
		}
		return n.rotateRight()
	}
	if r.depth() > l.depth()+1 {
		if r.left.depth() > r.right.depth() {
			n = n.with(l, r.rotateRight())
		}
		return n.rotateLeft()
	}
	return n
}

func (n *node[V]) edit(k string, v V, remove bool) *node[V] {
	if n == nil {
		if remove {
			return nil
		}
		return &node[V]{key: k, value: v, height: 1}
	}
	if k < n.key {
		return n.with(n.left.edit(k, v, remove), n.right).balance()
	}
	if k > n.key {
		return n.with(n.left, n.right.edit(k, v, remove)).balance()
	}
	if !remove {
		copy := *n
		copy.value = v
		return &copy
	}
	if n.left == nil {
		return n.right
	}
	if n.right == nil {
		return n.left
	}
	next := n.right
	for next.left != nil {
		next = next.left
	}
	return next.with(n.left, n.right.edit(next.key, v, true)).balance()
}

func (n *node[V]) Put(k string, v V) storage.View[V]                   { return n.edit(k, v, false) }
func (n *node[V]) Delete(k string) storage.View[V]                     { var zero V; return n.edit(k, zero, true) }
func (n *node[V]) Range(start, end string, visit func(string, V) bool) { n.walk(start, end, visit) }
func (n *node[V]) walk(start, end string, visit func(string, V) bool) bool {
	if n == nil {
		return true
	}
	if n.key > start && !n.left.walk(start, end, visit) {
		return false
	}
	if n.key >= start && n.key < end && !visit(n.key, n.value) {
		return false
	}
	return n.key >= end || n.right.walk(start, end, visit)
}
