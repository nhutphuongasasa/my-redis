package main

import (
	"log"
	"net"
)

type Handler func(*Value) *Value

var Handlers = map[string]Handler{
	"COMMAND": command,
	"GET":     get,
	"SET":     set,
}

func handle(conn net.Conn, v *Value) {
	cmd := v.array[0].bulk

	handler, ok := Handlers[cmd]

	if !ok {
		log.Println("invalid  command: ", cmd)
		w := NewWriter(conn)
		w.Write(&Value{typ: ERROR, error: "ERR unknown command '" + cmd + "'"})
		return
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

	DB.mu.RLock()
	val, ok := DB.store[name]
	DB.mu.RUnlock()

	if !ok {
		return &Value{typ: "NULL"}
	}

	return &Value{typ: BULK, bulk: val}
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

	DB.mu.Lock()
	DB.store[key] = val
	DB.mu.Unlock()

	return &Value{
		typ: STRING,
		str: "OK",
	}
}

func command(v *Value) *Value {
	return &Value{
		typ: STRING,
		str: "OKE",
	}
}
