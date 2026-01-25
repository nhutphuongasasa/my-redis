package main

import (
	"bufio"
	"log"
	"net"
	"os"
	"sync"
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

var UNIX_IS_EPOCH int64 = -62135596800

func main() {
	log.Println("reading redis config")
	conf := readConf("./redis.conf")

	state := NewAppState(conf)

	if conf.aofEnable {
		log.Println("Syncing AIF records")
		state.aof.Sync()
	}

	if len(conf.rdb) > 0 {
		SyncRDB(*conf)
		InitRDBTrackers(state)
	}

	listen, err := net.Listen("tcp", ":6379")

	if err != nil {
		log.Fatal("Không thể khởi động server:", err)
	}

	defer listen.Close()

	var wg sync.WaitGroup
	for {
		//doi ket noi den va accept neu khong co se ngu dong
		conn, err := listen.Accept()

		if err != nil {
			log.Println("Connection is error", err)
			os.Exit(1)
		}

		log.Println("Connection is accepted")

		//nhan thong tin tu client ghi vao buffer
		reader := bufio.NewReader(conn)

		wg.Add(1)
		go func() {
			handleConn(conn, reader, state)
			wg.Done()
		}()
	}

	wg.Wait()
}

func handleConn(conn net.Conn, reader *bufio.Reader, state *AppState) {
	log.Println("Accepted new connection: ", conn.LocalAddr().String())
	defer conn.Close()

	c := NewClient(conn)

	for {
		v := Value{
			typ: ARRAY,
		}

		err := v.readArray(reader)

		if err != nil {
			log.Println(err)
			break
		}

		handle(c, &v, state)
	}

	log.Println("Connection closed: ", conn.LocalAddr().String())
}

type AppState struct {
	conf          *Config
	aof           *Aof
	bgSaveRunning bool
	dbCopy        map[string]*Key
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

type Client struct {
	conn          net.Conn
	authenticated bool
}

func NewClient(conn net.Conn) *Client {
	return &Client{
		conn:          conn,
		authenticated: false,
	}
}
