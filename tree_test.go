// Independence of the views derived from one tree.

package memory

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestPersistentTree(t *testing.T) {
	v := New[int]()
	rng := rand.New(rand.NewSource(42))
	model := map[string]int{}
	for i := 0; i < 5000; i++ {
		key := fmt.Sprintf("%04d", rng.Intn(500))
		before := v
		old, found := model[key]
		if rng.Intn(3) == 0 {
			delete(model, key)
			v = v.Delete(key)
		} else {
			model[key] = i
			v = v.Put(key, i)
		}
		if got, ok := before.Get(key); got != old || ok != found {
			t.Fatal("snapshot modified")
		}
		checkSnapshot(t, v, model)
		if i%50 == 0 {
			last := ""
			count := 0
			v.Range("", "z", func(k string, n int) bool {
				if expected, ok := model[k]; k <= last || !ok || expected != n {
					t.Fatal(k, n)
				}
				last = k
				count++
				return true
			})
			if count != len(model) {
				t.Fatal(count, len(model))
			}
		}
	}
	checkSnapshot(t, v, model)
	if v.(*node[int]).depth() > 15 {
		t.Fatal("unbalanced")
	}
}
