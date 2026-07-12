package pagination_test

import (
	"context"
	"errors"
	"testing"

	"github.com/iamkanishka/increase-go/pagination"
)

// buildPages simulates a 3-page dataset of ints, fetched lazily: fetch is
// only invoked for pages that are actually consumed.
func buildPages(fetchCount *int) *pagination.Page[int] {
	page3Fetch := pagination.Fetcher[int](func(_ context.Context, _ string) (*pagination.Page[int], error) {
		*fetchCount++
		return pagination.New([]int{5, 6}, "", nil), nil
	})
	page2Fetch := pagination.Fetcher[int](func(_ context.Context, _ string) (*pagination.Page[int], error) {
		*fetchCount++
		return pagination.New([]int{3, 4}, "cursor3", page3Fetch), nil
	})
	*fetchCount++ // page 1 counts as already "fetched"
	return pagination.New([]int{1, 2}, "cursor2", page2Fetch)
}

func TestIteratorWalksAllPagesLazily(t *testing.T) {
	fetchCount := 0
	page := buildPages(&fetchCount)

	iter := pagination.NewIterator(page, nil)
	var got []int
	for iter.Next(context.Background()) {
		got = append(got, iter.Current())
	}
	if err := iter.Err(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []int{1, 2, 3, 4, 5, 6}
	if len(got) != len(want) {
		t.Fatalf("got %v items, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if fetchCount != 3 {
		t.Fatalf("expected exactly 3 page fetches, got %d", fetchCount)
	}
}

func TestIteratorStopsEarlyWithoutFetchingRemainingPages(t *testing.T) {
	fetchCount := 0
	page := buildPages(&fetchCount)

	iter := pagination.NewIterator(page, nil)
	iter.Next(context.Background())
	iter.Next(context.Background())
	// Exactly page 1's two items consumed; no further pages should have
	// been fetched yet.
	if fetchCount != 1 {
		t.Fatalf("expected no additional pages fetched yet, got fetchCount=%d", fetchCount)
	}
}

func TestIteratorSurfacesFetchErrors(t *testing.T) {
	boom := errors.New("boom")
	failingFetch := func(_ context.Context, _ string) (*pagination.Page[int], error) {
		return nil, boom
	}
	page := pagination.New([]int{1}, "cursor2", failingFetch)

	iter := pagination.NewIterator(page, nil)
	count := 0
	for iter.Next(context.Background()) {
		count++
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 item before the failing fetch, got %d", count)
	}
	if !errors.Is(iter.Err(), boom) {
		t.Fatalf("expected iter.Err() to be the fetch error, got %v", iter.Err())
	}
}

func TestIteratorSurfacesInitialError(t *testing.T) {
	boom := errors.New("initial failure")
	iter := pagination.NewIterator[int](nil, boom)
	if iter.Next(context.Background()) {
		t.Fatal("expected Next to return false immediately")
	}
	if !errors.Is(iter.Err(), boom) {
		t.Fatalf("expected initial error to surface, got %v", iter.Err())
	}
}

func TestPageHasNext(t *testing.T) {
	last := pagination.New([]int{1}, "", nil)
	if last.HasNext() {
		t.Fatal("expected HasNext to be false when NextCursor is empty")
	}
	withNext := pagination.New([]int{1}, "cursor", func(_ context.Context, _ string) (*pagination.Page[int], error) {
		return nil, nil
	})
	if !withNext.HasNext() {
		t.Fatal("expected HasNext to be true when NextCursor is set")
	}
}
