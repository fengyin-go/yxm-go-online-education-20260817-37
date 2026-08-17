package store

import (
	"fmt"
	"sync"
	"testing"

	"edu/internal/model"
)

func TestFavoriteStoreConcurrentCreatesAreSerialized(t *testing.T) {
	s := NewMemoryStore()
	const workers = 24

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		i := i
		go func() {
			defer wg.Done()
			f := &model.Favorite{
				ID:       fmt.Sprintf("fav-%02d", i),
				UserID:   fmt.Sprintf("user-%02d", i),
				CourseID: "course-race",
			}
			if err := s.CreateFavorite(f); err != nil {
				t.Errorf("create favorite %d: %v", i, err)
			}
		}()
	}
	wg.Wait()

	if got := len(s.ListFavorites()); got != workers {
		t.Fatalf("favorite count = %d, want %d", got, workers)
	}
}
