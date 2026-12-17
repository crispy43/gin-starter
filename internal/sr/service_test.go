package sr

import (
	"strconv"
	"sync"
	"testing"
)

func TestConcurrentCreateAndGet(t *testing.T) {
	const count = 50
	svc := New()
	ids := make(chan string, count)
	var wg sync.WaitGroup
	for i := range count {
		wg.Go(func() {
			title := "SR-" + strconv.Itoa(i)
			item, err := svc.Create(" "+title+" ", " 내용 ")
			if err != nil {
				t.Error(err)
				return
			}
			got, ok := svc.Get(item.ID)
			if !ok || got != item || got.Title != title || got.Body != "내용" {
				t.Errorf("unexpected SR for %s: %+v", title, got)
			}
			ids <- item.ID
		})
	}
	wg.Wait()
	close(ids)

	seen := make(map[string]bool)
	for id := range ids {
		if id == "" || seen[id] {
			t.Errorf("empty or duplicate id: %q", id)
		}
		seen[id] = true
	}
}
