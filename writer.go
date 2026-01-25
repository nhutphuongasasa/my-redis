package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
)

type Writer struct {
	writer io.Writer
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		writer: bufio.NewWriter(writer),
	}
}

func (w *Writer) Deserialize(v *Value) (reply string) {
	switch v.typ {
	case ARRAY:
		reply = fmt.Sprintf("*%d\r\n", len(v.array))
		for _, sub := range v.array {
			reply += w.Deserialize(&sub)
		}
	case STRING:
		reply = fmt.Sprintf("%s%s\r\n", v.typ, v.str)

	case INTEGER:
		reply = fmt.Sprintf("%s%d\r\n", v.typ, v.num)

	case BULK:
		reply = fmt.Sprintf("%s%d\r\n%s\r\n", v.typ, len(v.bulk), v.bulk)

	case ERROR:
		reply = fmt.Sprintf("%s%s\r\n", v.typ, v.error)

	case NULL:
		//-1 la khong ton tai
		reply = "$-1\r\n"
	default:
		log.Println("Invalid typ received")
	}

	return reply
}

func (w *Writer) Write(v *Value) {
	reply := w.Deserialize(v)
	//chuey bien byte sang thuc hien system call
	w.writer.Write([]byte(reply))
}

// ep kieu sang buffer thuc hien system call write ngay lap tuc
func (w *Writer) Flush() {
	w.writer.(*bufio.Writer).Flush()
}
