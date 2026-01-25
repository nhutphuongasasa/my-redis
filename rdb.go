package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"io"
	"log"
	"log/slog"
	"os"
	"path"
	"time"
)

type SnapshotTracker struct {
	keys   int
	ticker time.Ticker
	rdb    *RDBSnapshot
}

func NewSnapshotTracker(rdb *RDBSnapshot) *SnapshotTracker {
	return &SnapshotTracker{
		keys:   0,
		ticker: *time.NewTicker(time.Second * time.Duration(rdb.Secs)),
		rdb:    rdb,
	}
}

var trackers = []*SnapshotTracker{}

// duyet qua cac config ve rdb co torng file config
// bien chung thanh 1 cai tracker ton tai suot chuong trinh khi con song
func InitRDBTrackers(state *AppState) {
	slog.Info(
		"Init RDB check state",
		"rdb_paths", state.conf.rdb,
	)

	for _, rdbConfig := range state.conf.rdb {
		rdbLocal := rdbConfig
		tracker := NewSnapshotTracker(&rdbLocal)
		trackers = append(trackers, tracker)

		//thuc hien viec dem va kiem tra de thuc hien set gia tri
		go func(t *SnapshotTracker) {
			defer t.ticker.Stop()

			//tao 1 channel cu sau t second da set thi no gui du lieu vao luc do ben otrng for moi chay
			for range t.ticker.C {
				slog.Info(
					"RDB tracker status",   // Tin nhắn chính (Message)
					"current_keys", t.keys, // Cặp Key-Value 1
					"required", t.rdb.KeysChanged, // Cặp Key-Value 2
				)
				if t.keys >= t.rdb.KeysChanged {
					SaveRDB(state)
				}

				t.keys = 0
			}
		}(tracker)
	}
}

// duyet qua tat ca tracker va tang chu them 1
func IncreaseRDBTrackers() {
	slog.Info("Increase key of tracker")
	for _, t := range trackers {
		t.keys++
	}
}

func SaveRDB(state *AppState) {
	fp := path.Join(state.conf.dir, state.conf.rdbFn)
	f, err := os.OpenFile(fp, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		log.Println("Error opening rdb file", err)
		return
	}

	defer f.Close()

	log.Println("Saving DB to RDB file")
	var buf bytes.Buffer
	if state.bgSaveRunning {
		err = gob.NewEncoder(&buf).Encode(state.dbCopy)
	} else {
		DB.mu.RLock()
		//thuc hien ma hoa de giam dung luong
		//tang toc do doc len khi start redis ma co du leiu trong rdb
		//ma nhi phna no  co dung luong it hon cai text ngueyn ban
		err = gob.NewEncoder(&buf).Encode(&DB.store)

		DB.mu.RUnlock()
	}

	if err != nil {
		log.Println("Error encoding rdb file", err)
		return
	}

	data := buf.Bytes()

	bChecksum, err := Hash(&buf)
	if err != nil {
		log.Println("RDB - can not compute buffer checksum", err)
		return
	}

	_, err = f.Write(data)
	if err != nil {
		log.Println("RDb - can not write to file", err)
		return
	}

	if err = f.Sync(); err != nil {
		log.Println("RDb - can not flush to file", err)
		return
	}

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		log.Println("RDB - can not seek file", err)
		return
	}

	fChecksum, err := Hash(f)
	if err != nil {
		log.Println("RDB - can not compute file checksum", err)
		return
	}

	if bChecksum != fChecksum {
		log.Println("RDB - buf and file checksums do not match: \nf = %s\nb = %s\n", fChecksum, bChecksum)
		return
	}

	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		log.Println("RDB - can not seek to end", err)
		return
	}

	_, err = f.WriteString("\n" + bChecksum)
	if err != nil {
		log.Println("RDB - can not write footer checksum", err)
		return
	}

	if err = f.Sync(); err != nil {
		return
	}

	log.Println("Saved RDN file")
}

func SyncRDB(config Config) {
	fp := path.Join(config.dir, config.rdbFn)
	f, err := os.OpenFile(fp, os.O_CREATE|os.O_RDONLY, 0644)

	if err != nil {
		log.Println("Error opening rdb file: ", err)
		f.Close()
		return
	}

	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		log.Println("Error checking file", err)
		return
	}

	if info.Size() == 0 {
		log.Println("File is empty, skipping decode")
		return
	}

	err = gob.NewDecoder(f).Decode(&DB.store)
	if err != nil {
		log.Println("Error decoding rdb file: ", err)
		return
	}

	log.Println("Sync rdb file complete")
}

func Hash(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}

	//chueyn nhi phan sang thap luc phan cho de doc so sanh
	return hex.EncodeToString(h.Sum(nil)), nil
}
