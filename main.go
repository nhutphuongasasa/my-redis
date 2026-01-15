package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
)

/*
*theo quy dinh RESP
* (Dấu sao): Báo hiệu "Sắp có một cái danh sách (Array) gửi tới đây!".

$ (Dấu đô-la): Báo hiệu "Sắp có một đoạn văn bản dài (Bulk String) đây, chuẩn bị tinh thần!".

+ (Dấu cộng): Báo hiệu "Mọi chuyện ổn cả (Simple String)".

- (Dấu trừ): Báo hiệu "Toang rồi, có lỗi (Error)".

: (Dấu hai chấm): Báo hiệu "Đây là một số nguyên (Integer)"
\r\n (CRLF - Carriage Return Line Feed) là cách xuống dòng tiêu chuẩn trong các giao thức mạng cổ điển (như HTTP, SMTP)..

*2\r\n        <-- "Tui gửi 2 phần tử nè"
$4\r\n        <-- "Phần tử 1 dài 4 ký tự nè"
LLEN\r\n      <-- "Nội dung là LLEN"
$6\r\n        <-- "Phần tử 2 dài 6 ký tự nè"
mylist\r\n    <-- "Nội dung là mylist"
*/

// ngan chan trueyn cac bien keiu string chu khong phai valuetype
// ngan can 1 phan nao do cac  bien rac keiustring
type ValueType string

const (
	ARRAY  ValueType = "*"
	BULK   ValueType = "$"
	STRING ValueType = "+"
	ERROR  ValueType = "-"
	NULL   ValueType = ""
)

type Value struct {
	typ   ValueType
	bulk  string
	str   string
	error string
	array []Value
}

/*
*thuc hien lay phan tu  thu 1 torng buf la de xac dinh xem co bao nhieu phan tu cua array
 */
func (v *Value) readArray(reader io.Reader) {
	buf := make([]byte, 4)
	reader.Read(buf)
	arrLen, err := strconv.Atoi(string(buf[1]))

	if err != nil {
		log.Println("Read array error", err)
	}

	for range arrLen {
		bulk := v.readBulk(reader)
		v.array = append(v.array, bulk)
	}
}

func (v *Value) readBulk(reader io.Reader) Value {
	buf := make([]byte, 4)
	reader.Read(buf)

	n, err := strconv.Atoi(string(buf[1]))

	if err != nil {
		log.Println("Read bulk error", err)
		return Value{}
	}

	//+2 cho 2 ky tu cuoi la \r va \n
	bulkBuf := make([]byte, n+2)
	reader.Read(bulkBuf)

	bulk := string(bulkBuf[:n])
	return Value{
		typ:  BULK,
		bulk: bulk,
	}

}

func main() {
	listen, err := net.Listen("tcp", ":6379")

	if err != nil {
		log.Fatal("Không thể khởi động server:", err)
	}

	defer listen.Close()

	conn, err := listen.Accept()

	if err != nil {
		log.Println("Connection is error", err)
		os.Exit(1)
	}

	defer conn.Close()

	for {
		v := Value{
			typ: ARRAY,
		}

		v.readArray(conn)

		handle(conn, &v)

		fmt.Println(v.array)

		conn.Write([]byte("+OK\r\n"))
	}

}

type Handler func(*Value) *Value

var Handlers = map[string]Handler{}

var DB = map[string]string{}

func handle(conn net.Conn, v *Value) {
	cmd := v.array[0].bulk

	handler, ok := Handlers[cmd]

	if !ok {
		log.Println("invalid  command: ", cmd)
	}

	reply := handler(v)
	w := NewWriter(conn)
	w.Write(reply)
}

/*
* redis-cli se thu hien request voi lenh ["GET", "name"]
* nen can phai lau name keim tra trong db xem co khong de tra ve
 */
func get(v *Value) *Value {
	args := v.array[1:]

	if len(args) != 1 {
		return &Value{typ: "ERROR", error: "ERR invalid number of arguments for 'GET'"}
	}

	name := args[0].bulk

	val, ok := DB[name]

	if !ok {
		return &Value{typ: "NULL"}
	}

	return &Value{typ: "BULK", bulk: val}
}

/*
*cung tuong tu nhu getnhung se co them ["GET", "name", "value"]
 */
func set(v *Value) *Value {
	args := v.array[1:]

	if len(args) != 2 {
		return &Value{typ: "ERROR", error: "ERR invalid number of arguments for 'SET'"}
	}

	key := args[0].bulk
	val := args[1].bulk

	DB[key] = val

	return &Value{
		typ: STRING,
		str: "OK",
	}
}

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

	w.writer.Write([]byte(reply))
}
