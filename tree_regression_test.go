// Rotations, ranges and concurrent branches of the tree.

package memory

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"sync"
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

func TestTreeRangeStopsAtEveryDepth(t *testing.T) {
	view := New[int]()
	var keys []string
	for i := range 31 {
		key := fmt.Sprintf("%02d", i)
		keys = append(keys, key)
		view = view.Put(key, i)
	}
	for stop := 1; stop <= len(keys); stop++ {
		var got []string
		view.Range("", "z", func(key string, _ int) bool {
			got = append(got, key)
			return len(got) < stop
		})
		if !slices.Equal(got, keys[:stop]) {
			t.Fatalf("stop after %d: got %q", stop, got)
		}
	}
}

func TestTreeRangeSkipsUnrelatedSubtrees(t *testing.T) {
	// Misplaced keys reveal whether a subtree outside the range was entered.
	left := &node[int]{key: "m", left: &node[int]{key: "n", height: 1}, height: 2}
	left.Range("m", "z", func(key string, _ int) bool {
		if key != "m" {
			t.Fatal("entered left subtree", key)
		}
		return true
	})
	right := &node[int]{key: "m", right: &node[int]{key: "b", height: 1}, height: 2}
	right.Range("a", "m", func(key string, _ int) bool {
		t.Fatal("entered right subtree", key)
		return true
	})
}

func TestTreeBinaryRanges(t *testing.T) {
	keys := []string{"", "\x00", "\x00a", "a", "a\x00", "a\x00b", "\x7f", "\x80", "\xff", "\xff\x00"}
	base := New[int]()
	model := make(map[string]int)
	for i, key := range keys {
		base = base.Put(key, i)
		model[key] = i
	}
	for _, tc := range []struct {
		start, end string
		want       []string
	}{
		{"", "\xff\x01", keys},
		{"\x00", "a", keys[1:3]},
		{"a", "a\x00b", keys[3:5]},
		{"a\x00a", "\xff", keys[5:8]},
		{"\xff", "\xff\x00", keys[8:9]},
		{"\x80", "\x80", nil},
		{"\xff", "\x00", nil},
	} {
		for _, limit := range []int{len(keys) + 1, 2} {
			branch := base
			remaining := maps.Clone(model)
			var got []string
			base.Range(tc.start, tc.end, func(key string, value int) bool {
				if want, ok := model[key]; !ok || value != want {
					t.Fatalf("unexpected entry %q = %d", key, value)
				}
				got = append(got, key)
				branch = branch.Delete(key)
				return len(got) < limit
			})
			want := tc.want[:min(limit, len(tc.want))]
			if !slices.Equal(got, want) {
				t.Fatalf("Range(%q, %q) limit %d = %q; want %q", tc.start, tc.end, limit, got, want)
			}
			for _, key := range want {
				delete(remaining, key)
			}
			checkSnapshot(t, branch, remaining)
			checkSnapshot(t, base, model)
		}
	}
}

func TestTreeConcurrentBranches(t *testing.T) {
	base := New[int]()
	model := make(map[string]int)
	var keys [2048]string
	for i := range keys {
		keys[i] = fmt.Sprintf("%04d", i)
		base = base.Put(keys[i], i)
		model[keys[i]] = i
	}
	var branches [8]storage.View[int]
	var wg sync.WaitGroup
	for i := range branches {
		wg.Go(func() {
			view := base
			for j := 0; j < len(keys); j += 2 {
				view = view.Put(keys[j], -i-1).Delete(keys[j+1])
				if got, ok := view.Get(keys[j]); !ok || got != -i-1 {
					t.Errorf("branch %d: Get(%q) = %d, %v", i, keys[j], got, ok)
					return
				}
				if got, ok := base.Get(keys[j+1]); !ok || got != j+1 {
					t.Errorf("branch %d: base Get(%q) = %d, %v", i, keys[j+1], got, ok)
					return
				}
			}
			count := 0
			base.Range("", "z", func(key string, value int) bool {
				if count >= len(keys) || key != keys[count] || value != count {
					t.Errorf("branch %d: unexpected base entry %q = %d at %d", i, key, value, count)
					return false
				}
				count++
				return true
			})
			if count != len(keys) {
				t.Errorf("branch %d: visited %d base entries", i, count)
			}
			branches[i] = view
		})
	}
	wg.Wait()
	checkSnapshot(t, base, model)
	for i, view := range branches {
		if view == nil {
			t.Fatalf("branch %d did not finish", i)
		}
		want := make(map[string]int)
		for j := 0; j < len(keys); j += 2 {
			want[keys[j]] = -i - 1
		}
		checkSnapshot(t, view, want)
	}
}
