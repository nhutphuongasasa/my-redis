package main

import (
	"bufio"
	"io"
	"log"
	"os"
	"path"
)

type Aof struct {
	w    *Writer
	f    *os.File
	conf *Config
}

func NewAof(conf *Config) *Aof {
	aof := Aof{
		conf: conf,
	}

	fp := path.Join(aof.conf.dir, aof.conf.aofFn)
	f, err := os.OpenFile(fp, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		log.Println("cannot open", fp)
		return &aof
	}

	aof.f = f
	aof.w = NewWriter(f)

	return &aof
}

func (aof *Aof) Sync() {
	for {
		v := Value{}
		err := v.readArray(bufio.NewReader(aof.f))

		if err == io.EOF {
			break
		}

		if err != nil {
			log.Println("Unexpected error while AOF records: ", err)
		}

		blankState := NewAppState(&Config{})
		blankClient := Client{}

		set(&blankClient, &v, blankState)
	}
}
