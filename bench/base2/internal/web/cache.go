package web

import (
	"sync"
	"time"

	"toolshed/internal/clock"
	"toolshed/internal/journal"
	"toolshed/internal/store"
)

const (
	// maxAge is how long a cached list is used.
	maxAge = 30 * time.Second
	// maxLists bounds the memory for lists of searches nobody repeats.
	maxLists = 100
)

// listKey is what a cached item list depends on.
type listKey struct {
	search string
	sort   string
}

type cachedList struct {
	rows  []store.ItemRow
	built time.Time
}

// itemCache keeps the searched and sorted item lists, because the item page is
// open on the tablet all day and paging through it would sort the whole
// inventory again and again.
type itemCache struct {
	clock clock.Clock

	mu    sync.Mutex
	lists map[listKey]cachedList
}

func newItemCache(c clock.Clock) *itemCache {
	return &itemCache{clock: c, lists: map[listKey]cachedList{}}
}

// get returns the list for key and calls load if there is no fresh one. The
// lock is held while loading, so that a drop cannot be overtaken by an older
// list.
func (c *itemCache) get(key listKey, load func() ([]store.ItemRow, error)) ([]store.ItemRow, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.clock.Now()
	if list, ok := c.lists[key]; ok {
		if age := now.Sub(list.built); age >= 0 && age < maxAge {
			return list.rows, nil
		}
	}
	rows, err := load()
	if err != nil {
		return nil, err
	}
	if len(c.lists) >= maxLists {
		clear(c.lists)
	}
	c.lists[key] = cachedList{rows: rows, built: now}
	return rows, nil
}

// drop forgets all lists.
func (c *itemCache) drop(journal.Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.lists)
}
