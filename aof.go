package main

import (
	"bufio"
	"bytes"
	"io"
	"log"
	"log/slog"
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

func (aof *Aof) Rewrite(cp map[string]*Item) {
	var b bytes.Buffer
	aof.w = NewWriter(&b)

	if err := aof.f.Truncate(0); err != nil {
		slog.Info(
			"AOF rewrite - truncate error",
			"err", err,
		)
		return
	}

	if _, err := aof.f.Seek(0, 0); err != nil {
		slog.Info(
			"AOF rewrite - seek error",
			"err", err,
		)
		return
	}

	fwriter := NewWriter(aof.f)
	for k, v := range cp {
		cmd := Value{
			typ:  BULK,
			bulk: "SET",
		}
		key := Value{
			typ:  BULK,
			bulk: k,
		}
		val := Value{
			typ:  BULK,
			bulk: v.V,
		}

		arr := Value{
			typ: ARRAY,
			array: []Value{
				cmd, key, val,
			},
		}
		fwriter.Write(&arr)
	}

	if _, err := b.WriteTo(aof.f); err != nil {
		slog.Info("AOF rewrite - write buffer error", "err", err)
	}

	aof.w = NewWriter(aof.f)
}
