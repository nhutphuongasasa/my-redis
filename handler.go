package main

import (
	"log"
	"net"
)

type Handler func(*Value, *AppState) *Value

var Handlers = map[string]Handler{
	"COMMAND": command,
	"GET":     get,
	"SET":     set,
}

func handle(conn net.Conn, v *Value, state *AppState) {
	cmd := v.array[0].bulk

	//kiem tra xem la lenh gi set hay get hay command
	handler, ok := Handlers[cmd]

	if !ok {
		log.Println("invalid  command: ", cmd)
		w := NewWriter(conn)
		w.Write(&Value{typ: ERROR, error: "ERR unknown command '" + cmd + "'"})
		return
	}

	reply := handler(v, state)
	w := NewWriter(conn)
	w.Write(reply)
	w.Flush()
}

/*
* redis-cli se thu hien request voi lenh ["GET", "name"]
* nen can phai lau name keim tra trong db xem co khong de tra ve
 */
func get(v *Value, state *AppState) *Value {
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
func set(v *Value, state *AppState) *Value {
	args := v.array[1:]

	if len(args) != 2 {
		return &Value{typ: "ERROR", error: "ERR invalid number of arguments for 'SET'"}
	}

	key := args[0].bulk
	val := args[1].bulk

	DB.mu.Lock()
	DB.store[key] = val

	if state.conf.aofEnable {
		log.Println("saving AOF record")
		state.aof.w.Write(v)
	}
	DB.mu.Unlock()

	return &Value{
		typ: STRING,
		str: "OK",
	}
}

func command(v *Value, state *AppState) *Value {
	return &Value{
		typ: STRING,
		str: "OKE",
	}
}
