package main

import (
	"sync"
	"time"
)

type Database struct {
	store map[string]*Key
	mu    sync.RWMutex
}

func NewDatabase() *Database {
	return &Database{
		store: map[string]*Key{},
		mu:    sync.RWMutex{},
	}
}

var DB = NewDatabase()

func (db *Database) Set(k string, v string) {
	db.store[k] = &Key{
		V: v,
	}
}

func (db *Database) delete(k string) {
	delete(db.store, k)
}

type Key struct {
	V      string
	Expire time.Time
}
