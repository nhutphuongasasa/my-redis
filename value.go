package main

import (
	"bufio"
	"io"
	"log"
	"strconv"
)

type ValueType string

const (
	ARRAY   ValueType = "*"
	BULK    ValueType = "$"
	STRING  ValueType = "+"
	ERROR   ValueType = "-"
	NULL    ValueType = ""
	INTEGER ValueType = ":"
)

type Value struct {
	typ   ValueType
	bulk  string
	str   string
	error string
	num   int
	array []Value
}

/*
*thuc hien lay phan tu  thu 1 torng buf la de xac dinh xem co bao nhieu phan tu cua array
 */
func (v *Value) readArray(reader *bufio.Reader) error {
	//choi doi cho den khi co du lieu di vao
	line, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	arrLen, _ := strconv.Atoi(line[1 : len(line)-2])

	for i := 0; i < arrLen; i++ {
		bulk, _ := v.readBulk(reader)
		v.array = append(v.array, bulk)
	}
	return nil
}

func (v *Value) readBulk(reader *bufio.Reader) (Value, error) {
	line, _ := reader.ReadString('\n')
	n, _ := strconv.Atoi(line[1 : len(line)-2])

	bulkBuf := make([]byte, n)
	io.ReadFull(reader, bulkBuf)

	reader.ReadString('\n')

	log.Println("read bulk: ", string(bulkBuf))

	return Value{
		typ:  BULK,
		bulk: string(bulkBuf),
	}, nil
}
