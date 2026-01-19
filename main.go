package main

import (
	"bufio"
	"log"
	"net"
	"os"
	"time"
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

func main() {
	log.Println("reading redis config")
	conf := readConf("./redis.conf")

	state := NewAppState(conf)

	if conf.aofEnable {
		log.Println("Syncing AIF records")
		state.aof.Sync()
	}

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

	reader := bufio.NewReader(conn)

	for {
		v := Value{
			typ: ARRAY,
		}

		v.readArray(reader)

		handle(conn, &v, state)

	}

}

type AppState struct {
	conf *Config
	aof  *Aof
}

func NewAppState(config *Config) *AppState {
	state := AppState{
		conf: config,
	}

	if config.aofEnable {
		state.aof = NewAof(config)

		if config.aofFSync == EverySec {
			go func() {
				t := time.NewTicker(time.Second)
				defer t.Stop()

				for range t.C {
					state.aof.w.Flush()
				}
			}()
		}
	}

	return &state
}
