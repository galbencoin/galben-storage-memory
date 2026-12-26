package memory

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"galben.org/node/internal/storage"
)

func checkTree(t *testing.T, n *node[int], keys *[]string) int {
	t.Helper()
	if n == nil {
		return 0
	}
	left := checkTree(t, n.left, keys)
	*keys = append(*keys, n.key)
	right := checkTree(t, n.right, keys)
	if left-right > 1 || right-left > 1 || n.height != 1+max(left, right) {
		t.Fatalf("invalid AVL node %q: left=%d right=%d height=%d", n.key, left, right, n.height)
	}
	return n.height
}

func checkSnapshot(t *testing.T, view storage.View[int], model map[string]int) {
	t.Helper()
	var keys []string
	checkTree(t, view.(*node[int]), &keys)
	want := make([]string, 0, len(model))
	for key, value := range model {
		want = append(want, key)
		if got, ok := view.Get(key); !ok || got != value {
			t.Fatalf("Get(%q) = %d, %v; want %d, true", key, got, ok, value)
		}
	}
	slices.Sort(want)
	if !slices.Equal(keys, want) {
		t.Fatalf("tree keys = %v; want %v", keys, want)
	}
}

func TestTreeRotationsAndSnapshots(t *testing.T) {
	for _, order := range []string{"abc", "cba", "acb", "cab"} {
		t.Run(order, func(t *testing.T) {
			empty := New[int]()
			view := empty
			for i, key := range order {
				view = view.Put(string(key), i)
			}
			model := map[string]int{}
			for i, key := range order {
				model[string(key)] = i
			}
			checkSnapshot(t, view, model)
			if view.(*node[int]).key != "b" {
				t.Fatal("rotation did not balance the root")
			}
			checkSnapshot(t, view.Delete("b"), map[string]int{"a": model["a"], "c": model["c"]})
			checkSnapshot(t, view.Put("b", 42), map[string]int{"a": model["a"], "b": 42, "c": model["c"]})
			checkSnapshot(t, view.Delete("missing"), model)
			checkSnapshot(t, view, model)
			checkSnapshot(t, empty.Delete("missing"), nil)
			checkSnapshot(t, view.Delete("a").Delete("b").Delete("c"), nil)
		})
	}
}

func TestTreeRangeBoundaries(t *testing.T) {
	view := New[int]().Put("", 0).Put("a", 1).Put("b", 2).Put("c", 3).Put("d", 4)
	for _, tc := range []struct {
		start, end string
		want       []string
	}{{"", "a", []string{""}}, {"a", "d", []string{"a", "b", "c"}}, {"ab", "d", []string{"b", "c"}}, {"b", "b", nil}, {"d", "a", nil}, {"x", "z", nil}} {
		var got []string
		view.Range(tc.start, tc.end, func(key string, value int) bool {
			if expected, ok := view.Get(key); !ok || expected != value {
				t.Fatal(key, value)
			}
			got = append(got, key)
			return true
		})
		if !slices.Equal(got, tc.want) {
			t.Fatalf("Range(%q, %q) = %q; want %q", tc.start, tc.end, got, tc.want)
		}
	}
	for _, want := range [][]string{{""}, {"", "a"}, {"", "a", "b", "c"}} {
		var got []string
		view.Range("", "z", func(key string, _ int) bool {
			got = append(got, key)
			return len(got) < len(want)
		})
		if !slices.Equal(got, want) {
			t.Fatal("range continued after visitor returned false", got)
		}
	}
	if value, ok := view.Get("missing"); ok || value != 0 {
		t.Fatal("missing key", value, ok)
	}
}

func TestTreeRandomBranches(t *testing.T) {
	type snapshot struct {
		view  storage.View[int]
		model map[string]int
	}
	rng := rand.New(rand.NewSource(74))
	history := []snapshot{{New[int](), map[string]int{}}}
	for i := 0; i < 800; i++ {
		base := history[rng.Intn(len(history))]
		model := make(map[string]int, len(base.model))
		for key, value := range base.model {
			model[key] = value
		}
		view := base.view
		key := fmt.Sprintf("%02d", rng.Intn(32))
		if rng.Intn(3) == 0 {
			delete(model, key)
			view = view.Delete(key)
		} else {
			model[key] = i
			view = view.Put(key, i)
		}
		checkSnapshot(t, view, model)
		checkSnapshot(t, base.view, base.model)
		history = append(history, snapshot{view, model})
	}
	for _, saved := range history {
		checkSnapshot(t, saved.view, saved.model)
	}
}
