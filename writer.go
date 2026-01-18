package main

import (
	"bufio"
	"fmt"
	"io"
)

type Writer struct {
	writer io.Writer
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		writer: bufio.NewWriter(writer),
	}
}

func (w *Writer) Write(v *Value) {
	var reply string

	switch v.typ {
	case STRING:
		reply = fmt.Sprintf("%s%s\r\n", v.typ, v.str)

	case BULK:
		reply = fmt.Sprintf("%s%d\r\n%s\r\n", v.typ, len(v.bulk), v.bulk)

	case ERROR:
		reply = fmt.Sprintf("%s%s\r\n", v.typ, v.error)

	case NULL:
		//-1 la khong ton tai
		reply = "$-1\r\n"
	}

	//chuey bien byte sang thuc hien system call
	w.writer.Write([]byte(reply))
	//ep kieu sang buffer thuc hien system call write ngay lap tuc
	w.writer.(*bufio.Writer).Flush()
}
