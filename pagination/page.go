// Package pagination provides a generic, lazy cursor-based paginator used
// by every List method across this SDK.
package pagination

import "context"

// Fetcher fetches the page of results at the given cursor. An empty
// cursor fetches the first page. Each resource's List method builds one
// of these closures over its own service and query parameters, which is
// how a Page knows how to fetch what comes after it without pagination
// needing to know anything about HTTP or resource-specific parameters.
type Fetcher[T any] func(ctx context.Context, cursor string) (*Page[T], error)

// Page holds one page of list results, along with everything needed to
// lazily fetch the next one on demand.
type Page[T any] struct {
	Data       []T
	NextCursor string
	fetch      Fetcher[T]
}

// New constructs a Page. Resource List methods call this after decoding
// a list response; it is not meant to be called directly by SDK users.
func New[T any](data []T, nextCursor string, fetch Fetcher[T]) *Page[T] {
	return &Page[T]{Data: data, NextCursor: nextCursor, fetch: fetch}
}

// HasNext reports whether another page of results follows this one.
func (p *Page[T]) HasNext() bool {
	return p != nil && p.NextCursor != ""
}

// NextPage fetches the next page of results. It returns (nil, nil) if
// this is already the last page — callers should check HasNext first,
// or check for a nil page in the result, rather than treating "no more
// pages" as an error.
func (p *Page[T]) NextPage(ctx context.Context) (*Page[T], error) {
	if !p.HasNext() {
		return nil, nil
	}
	return p.fetch(ctx, p.NextCursor)
}

// Iterator lazily walks every item across a Page and all of its
// subsequent pages, fetching each new page only when the current one is
// exhausted. Use it with a for loop:
//
//	iter := accounts.ListAutoPaging(ctx, params)
//	for iter.Next(ctx) {
//		account := iter.Current()
//		// ...
//	}
//	if err := iter.Err(); err != nil {
//		// handle error
//	}
type Iterator[T any] struct {
	page *Page[T]
	idx  int
	cur  T
	err  error
}

// NewIterator builds a lazy Iterator starting from the given first page
// (or a (nil, err) pair straight from a failed initial List call, which
// Iterator surfaces via Err on the first call to Next).
func NewIterator[T any](page *Page[T], err error) *Iterator[T] {
	return &Iterator[T]{page: page, err: err}
}

// Next advances the iterator, fetching the next page over the network
// only when the current page's items are exhausted. It returns false
// when iteration is over, either because every page has been consumed
// or because an error occurred (check Err to distinguish the two).
func (it *Iterator[T]) Next(ctx context.Context) bool {
	if it.err != nil {
		return false
	}
	for it.page != nil && it.idx >= len(it.page.Data) {
		if !it.page.HasNext() {
			it.page = nil
			return false
		}
		next, err := it.page.NextPage(ctx)
		if err != nil {
			it.err = err
			return false
		}
		it.page = next
		it.idx = 0
	}
	if it.page == nil || it.idx >= len(it.page.Data) {
		return false
	}
	it.cur = it.page.Data[it.idx]
	it.idx++
	return true
}

// Current returns the item most recently advanced to by Next.
func (it *Iterator[T]) Current() T { return it.cur }

// Err returns the first error encountered while iterating, if any.
func (it *Iterator[T]) Err() error { return it.err }
