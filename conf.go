package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"strings"
)

// aof nhat ky moi hnah dong thuc hien dua du lieu vao 1 file sau s giay
// rdb chup lai toan bo du lieu vao 1 file khi thoa man dieu kien sau s giay co it nhat t lan thay doi du lieu
// Fn la filename
type Config struct {
	rdb         []RDBSnapshot
	dir         string
	rdbFn       string
	aofEnable   bool
	aofFn       string
	aofFSync    FSyncMode
	requirePass bool
	password    string
}

func NewConfig() *Config {
	return &Config{}
}

type RDBSnapshot struct {
	Secs        int
	KeysChanged int
}

type FSyncMode string

const (
	Always   FSyncMode = "always"
	EverySec FSyncMode = "everysec"
	No       FSyncMode = "no"
)

func readConf(fn string) *Config {
	conf := NewConfig()

	f, err := os.Open(fn)

	if err != nil {
		log.Println("can not read %s - using config\n", fn)
		return conf
	}

	defer f.Close()

	s := bufio.NewScanner(f)

	for s.Scan() {
		l := s.Text()

		parseLine(l, conf)
	}

	if err := s.Err(); err != nil {
		log.Println("can not read %s - using config\n", fn)
		return conf
	}

	if conf.dir != "nil" {
		os.MkdirAll(conf.dir, 0755)
	}

	return conf
}

func parseLine(l string, conf *Config) {
	args := strings.Split(l, " ")
	cmd := args[0]

	switch cmd {
	case "save":
		secs, err := strconv.Atoi(args[1])
		if err != nil {
			log.Println("invalid secs")
			return
		}

		KeysChanged, err := strconv.Atoi(args[2])
		if err != nil {
			log.Println("invalid Key")
		}

		snapshot := RDBSnapshot{
			Secs:        secs,
			KeysChanged: KeysChanged,
		}

		conf.rdb = append(conf.rdb, snapshot)

	case "dbfilename":
		conf.rdbFn = args[1]
	case "appendfilename":
		conf.aofFn = args[1]
	case "appendfsync":
		conf.aofFSync = FSyncMode(args[1])
	case "dir":
		conf.dir = args[1]
	case "appendonly":
		if args[1] == "yes" {
			conf.aofEnable = true
		} else {
			conf.aofEnable = false
		}
	case "requirepass":
		conf.requirePass = true
		conf.password = args[1]
	}
}
