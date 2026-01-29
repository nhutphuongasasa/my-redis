package main

import "time"

type Item struct {
	V          string
	Expire     time.Time
	LastAccess time.Time
	Accesses   int
}

func (i *Item) shouldExpire() bool {
	return i.Expire.Unix() != UNIX_IS_EPOCH && time.Until(i.Expire).Seconds() <= 0
}

func (key *Item) storageSize(name string) int {
	stringHeader := 16
	expHeader := 24
	mapEntrySize := 32

	return stringHeader + len(name) + stringHeader + len(key.V) + expHeader + mapEntrySize
}
