package main

import (
	"bufio"
	"io"
	"log"
	"log/slog"
	"strconv"
	"strings"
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

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		slog.Info(
			"Error in reading line",
			"err", err,
		)
		return "", err
	}

	return strings.TrimSuffix(line, "\r\n"), nil
}

/*
*thuc hien lay phan tu  thu 1 torng buf la de xac dinh xem co bao nhieu phan tu cua array
 */
func (v *Value) readArray(reader *bufio.Reader) error {
	//choi doi cho den khi co du lieu di vao
	//doc dung dong dau tien  xem co bao nhieu phan tu torng array
	line, err := readLine(reader)
	if err != nil {
		return err
	}

	arrLen, err := strconv.Atoi(line[1:])
	if err != nil {
		slog.Info(
			"Error in convert to int in check amount of array",
			"err", err,
		)
		return err
	}

	for i := 0; i < arrLen; i++ {
		bulk, err := v.readBulk(reader)
		if err != nil {
			return err
		}
		v.array = append(v.array, bulk)
	}
	return nil
}

func (v *Value) readBulk(reader *bufio.Reader) (Value, error) {
	line, err := readLine(reader)
	if err != nil {
		return Value{}, err
	}
	n, err := strconv.Atoi(line[1 : len(line)-2])
	if err != nil {
		return Value{}, err
	}

	bulkBuf := make([]byte, n)
	io.ReadFull(reader, bulkBuf)

	reader.ReadString('\n')

	log.Println("read bulk: ", string(bulkBuf))

	return Value{
		typ:  BULK,
		bulk: string(bulkBuf),
	}, nil
}
