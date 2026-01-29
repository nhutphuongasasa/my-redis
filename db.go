package main

import (
	"errors"
	"log/slog"
	"sort"
	"sync"
	"time"
)

type Database struct {
	store    map[string]*Item
	expStore map[string]*Item
	mu       sync.RWMutex
	mem      int
}

func NewDatabase() *Database {
	return &Database{
		store: map[string]*Item{},
		mu:    sync.RWMutex{},
	}
}

var DB = NewDatabase()

func (db *Database) evictKeys(state *AppState, requiredMem int) error {
	if state.conf.eviction == NoEviction {
		slog.Info("Maximum memory reached")
		return errors.New("Maximum memory reached")
	}

	samples := sampleKeys(state)

	enoughMemFreed := func() bool {
		if db.mem+requiredMem < int(state.conf.maxMem) {
			return true
		} else {
			return false
		}
	}

	evictUntilMemFreed := func(samples []sample) {
		for _, s := range samples {
			slog.Info("Evicting", "Key", s.k)
			db.delete(s.k)
			if enoughMemFreed() {
				break
			}
		}
	}

	switch state.conf.eviction {
	case AllKeysRandom:
		evictUntilMemFreed(samples)
	case AllKeysLRU:
		sort.Slice(samples, func(i, j int) bool {
			return samples[i].v.LastAccess.After(samples[j].v.LastAccess)
		})
		evictUntilMemFreed(samples)
	case AllKeysLFU:
		sort.Slice(samples, func(i, j int) bool {
			return samples[i].v.Accesses < samples[j].v.Accesses
		})
		evictUntilMemFreed(samples)
	}

	return nil
}

func (db *Database) Get(k string) (i *Item, ok bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	item, ok := db.store[k]
	if !ok {
		return item, ok
	}

	expired := db.tryExpire(item, k)
	if expired {
		return &Item{}, false
	}

	item.Accesses++
	item.LastAccess = time.Now()

	db.mu.RUnlock()

	slog.Info("item accessed",
		"key", k,
		"accesses", item.Accesses,
		"at", item.LastAccess,
	)
	return item, ok
}

func (db *Database) tryExpire(i *Item, k string) bool {
	if i.shouldExpire() {
		DB.mu.Lock()
		DB.delete(k)
		DB.mu.Unlock()

		return false
	}

	return true
}

func (db *Database) Set(k string, v string, state *AppState) error {
	if old, ok := db.store[k]; ok {
		oldMem := old.storageSize(k)
		db.mem -= oldMem
	}

	key := &Item{
		V: v,
	}
	kMem := key.storageSize(k)

	outOfMem := state.conf.maxMem > 0 && db.mem+kMem >= int(state.conf.maxMem)
	if outOfMem {
		err := db.evictKeys(state, kMem)
		if err != nil {
			return err
		}
	}

	db.store[k] = key
	db.mem += kMem
	slog.Info("Set memory", "memory", db.mem)

	return nil
}

func (db *Database) delete(k string) {
	key, ok := db.store[k]
	if !ok {
		return
	}

	kMem := key.storageSize(k)

	delete(db.store, k)
	db.mem -= kMem

	slog.Info("Delete memory", "memory", db.mem)
}
