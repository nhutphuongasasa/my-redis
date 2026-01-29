package main

import (
	"bufio"
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

// aof nhat ky moi hnah dong thuc hien dua du lieu vao 1 file sau s giay
// rdb chup lai toan bo du lieu vao 1 file khi thoa man dieu kien sau s giay co it nhat t lan thay doi du lieu
// Fn la filename
type Config struct {
	config_fp   string
	rdb         []RDBSnapshot
	dir         string
	rdbFn       string
	aofEnable   bool
	aofFn       string
	aofFSync    FSyncMode
	requirePass bool
	password    string
	maxMem      int64
	eviction    Eviction
	memSamples  int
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

type Eviction string

const (
	NoEviction     Eviction = "noeviction"
	AllKeysRandom  Eviction = "allkeys-random"
	AllKeysLRU     Eviction = "allkeys-lru"
	AllKeysLFU     Eviction = "allkeys-lfu"
	VolatileRandom Eviction = "volatile-random"
	VolatileLRU    Eviction = "volatile-lru"
	VolatileLFU    Eviction = "volatile-lfu"
	VolatileTLL    Eviction = "volatile-tll"
)

func readConf(fn string) *Config {
	conf := NewConfig()
	conf.config_fp = fn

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
	case "maxmemory":
		maxMem, err := parseMem(args[1])
		if err != nil {
			slog.Info("Cannot parse max memory")
			conf.maxMem = 0
			break
		}

		conf.maxMem = maxMem
	case "maxmemory-policy":
		conf.eviction = Eviction(args[1])
	case "maxmemory-samples":
		memSamples, err := strconv.Atoi(args[1])
		if err != nil {
			slog.Info("Cannot parse memory-samples")
			conf.memSamples = 50
			break
		}

		conf.memSamples = memSamples
	}
}

func parseMem(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToLower(s))

	var multiplier = 1

	switch {
	case strings.HasSuffix(s, "kb"):
		multiplier = 1024
		s = strings.TrimSuffix(s, "kb")
	case strings.HasSuffix(s, "mb"):
		multiplier = 1024 * 1024
		s = strings.TrimSuffix(s, "mb")
	case strings.HasSuffix(s, "gb"):
		multiplier = 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, "gb")
	}

	num, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	}
	return num * int64(multiplier), nil
}
