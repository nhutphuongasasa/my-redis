package main

// trong expire
//1 la co gia tri va set expire thanh cong
//0 la khnog lay duoc gia tri

// trong ttl
// -1 la co gia tri nhung co trang thai vinh vien
//-2 la khong co gia tri torng bo nho
// N > 0 la so giay con lai truoc khi bi xoa
import (
	"log"
	"log/slog"
	"maps"
	"path/filepath"
	"strconv"
	"time"
)

type Handler func(*Client, *Value, *AppState) *Value

var Handlers = map[string]Handler{
	"COMMAND": command,
	"GET":     get,
	"SET":     set,
	"DEL":     del,
	"EXISTS":  exists,
	"KEYS":    keys,
	"SAVE":    save,
	"FLUSHDB": flushdb,
	"DBSIZE":  dbsize,
	"AUTH":    auth,
	"TTL":     ttl,
	"EXPIRE":  expire,
}

var SafeCMD = []string{
	"COMMAND",
	"AUTH",
}

func handle(client *Client, v *Value, state *AppState) {
	cmd := v.array[0].bulk

	slog.Debug(
		"Check Auth Status",
		"cmd", cmd,
		"authenticated", client.authenticated,
		"requirePass", state.conf.requirePass,
	)

	//kiem tra xem la lenh gi set hay get hay command
	handler, ok := Handlers[cmd]
	w := NewWriter(client.conn)

	if !ok {
		slog.Info(
			"invalid  command: ",
			"cmd", cmd,
		)
		w.Write(&Value{typ: ERROR, error: "ERR invalid command '" + cmd + "'"})
		w.Flush()
		return
	}

	if state.conf.requirePass && !client.authenticated && !contains(SafeCMD, cmd) {
		w.Write(&Value{typ: ERROR, error: "Authentication is required '" + cmd + "'"})
		w.Flush()
		return
	}

	reply := handler(client, v, state)
	w.Write(reply)
	w.Flush()
}

/*
* redis-cli se thu hien request voi lenh ["GET", "name"]
* nen can phai lau name keim tra trong db xem co khong de tra ve
 */
func get(client *Client, v *Value, state *AppState) *Value {
	args := v.array[1:]

	if len(args) != 1 {
		return &Value{typ: "ERROR", error: "ERR invalid number of arguments for 'GET'"}
	}

	name := args[0].bulk

	DB.mu.RLock()
	val, ok := DB.store[name]
	DB.mu.RUnlock()

	if !ok {
		return &Value{typ: NULL}
	}

	if val.Expire.Unix() != UNIX_IS_EPOCH && time.Until(val.Expire).Seconds() <= 0 {
		DB.mu.Lock()
		DB.delete(name)
		DB.mu.Unlock()

		return &Value{typ: NULL}
	}

	return &Value{typ: BULK, bulk: val.V}
}

/*
*cung tuong tu nhu getnhung se co them ["GET", "name", "value"]
 */
func set(client *Client, v *Value, state *AppState) *Value {
	args := v.array[1:]

	if len(args) != 2 {
		return &Value{typ: "ERROR", error: "ERR invalid number of arguments for 'SET'"}
	}

	key := args[0].bulk
	val := args[1].bulk

	slog.Info(
		"Set usecase",
		"key", key, // Key sạch, không dấu :
		"value", val, // Key sạch
		"aofFSync", state.conf.aofFSync,
		"rdnRule", state.conf.rdb,
	)

	DB.mu.Lock()
	DB.Set(key, val)

	if state.conf.aofEnable {
		slog.Info("saving AOF record")
		state.aof.w.Write(v)

		//user se lua chon  hieu suat hay do on dinh
		//neu always thi se luon flush nhung no se bat system call moi lan set lam tang de tre
		//khong always thi se doi buffer day moi day xuong nhanh hon rat nhieu
		if state.conf.aofFSync == Always {
			state.aof.w.Flush()
		}
	}

	if len(state.conf.rdb) > 0 {
		slog.Info("start init RDB trackers")
		IncreaseRDBTrackers()
	}

	DB.mu.Unlock()
	slog.Info("Finish saving AOF record")

	return &Value{
		typ: STRING,
		str: "OK",
	}
}

func command(client *Client, v *Value, state *AppState) *Value {
	return &Value{
		typ: STRING,
		str: "OKE",
	}
}

func del(client *Client, v *Value, state *AppState) *Value {
	args := v.array[1:]
	var n int

	DB.mu.Lock()

	for _, arg := range args {
		_, ok := DB.store[arg.bulk]

		delete(DB.store, arg.bulk)
		if ok {
			n++
		}
	}

	DB.mu.Unlock()

	return &Value{
		typ: INTEGER,
		num: n,
	}
}

func exists(client *Client, v *Value, state *AppState) *Value {
	args := v.array[1:]
	var n int

	DB.mu.RLock()

	for _, arg := range args {
		_, ok := DB.store[arg.bulk]
		if ok {
			n++
		}
	}

	DB.mu.RUnlock()

	return &Value{
		typ: INTEGER,
		num: n,
	}
}

func keys(client *Client, v *Value, state *AppState) *Value {
	args := v.array[1:]
	if len(args) > 1 {
		return &Value{
			typ:   ERROR,
			error: "Error invalid number of arguments for 'KEY'",
		}
	}

	pattern := args[0].bulk

	DB.mu.RLock()
	var matches []string

	for key := range DB.store {
		matched, err := filepath.Match(pattern, key)

		if err != nil {
			log.Printf("Error matching keys: (pattern: %s), (key: %s) - %v", pattern, key, err)
			continue
		}

		if matched {
			matches = append(matches, key)
		}
	}

	DB.mu.RUnlock()

	reply := Value{
		typ: ARRAY,
	}

	for _, m := range matches {
		reply.array = append(
			reply.array,
			Value{
				typ:  BULK,
				bulk: m,
			},
		)
	}

	return &reply
}

func save(client *Client, v *Value, state *AppState) *Value {
	SaveRDB(state)

	return &Value{
		typ: STRING,
		str: "OKE",
	}
}

func bgSave(client *Client, v *Value, state *AppState) *Value {
	if state.bgSaveRunning {
		return &Value{
			typ:   ERROR,
			error: "Error background saving already running in process",
		}
	}

	cp := make(map[string]*Key, len(DB.store))

	DB.mu.RLock()

	maps.Copy(cp, DB.store)

	state.bgSaveRunning = true
	state.dbCopy = cp

	go func() {
		defer func() {
			state.bgSaveRunning = false
			state.dbCopy = nil
		}()

		SaveRDB(state)
	}()

	return &Value{
		typ: STRING,
		str: "OKE",
	}
}

func flushdb(client *Client, v *Value, state *AppState) *Value {
	DB.mu.Lock()

	DB.store = map[string]*Key{}

	DB.mu.Unlock()

	return &Value{
		typ: STRING,
		str: "OK",
	}
}

func dbsize(client *Client, v *Value, state *AppState) *Value {
	DB.mu.RLock()

	size := len(DB.store)

	DB.mu.RUnlock()

	return &Value{
		typ: INTEGER,
		num: size,
	}
}

func auth(client *Client, v *Value, state *AppState) *Value {
	args := v.array[1:]
	if len(args) != 1 {
		return &Value{
			typ:   ERROR,
			error: "ERROR invalid number of arguments for AUTH",
		}
	}

	p := args[0].bulk
	if state.conf.password == p {
		client.authenticated = true
		return &Value{
			typ: STRING,
			str: "OK",
		}
	} else {
		client.authenticated = false
		return &Value{
			typ:   ERROR,
			error: "ERROR invalid password",
		}
	}
}

func expire(c *Client, v *Value, state *AppState) *Value {
	args := v.array[1:]
	if len(args) != 2 {
		return &Value{
			typ:   ERROR,
			error: "Error invalid number of argument for 'EXPIRE'",
		}
	}

	k := args[0].bulk
	expire := args[1].bulk

	expireSecond, err := strconv.Atoi(expire)
	if err != nil {
		slog.Info("Error in parse expire time")
		return &Value{
			typ:   ERROR,
			error: "Error in parse expire time",
		}
	}

	DB.mu.RLock()
	key, ok := DB.store[k]
	if !ok {
		return &Value{
			typ: INTEGER,
			num: 0,
		}
	}

	key.Expire = time.Now().Add(time.Second * time.Duration(expireSecond))
	DB.mu.RUnlock()

	return &Value{
		typ: INTEGER,
		num: 1,
	}
}

func ttl(c *Client, v *Value, state *AppState) *Value {
	args := v.array[1:]
	if len(args) != 1 {
		return &Value{
			typ:   ERROR,
			error: "Error invalid number of argument for 'EXPIRE'",
		}
	}

	k := args[0].bulk
	slog.Info(
		"TTL usecase",
		"key", k,
	)

	DB.mu.RLock()
	key, ok := DB.store[k]
	expireTime := key.Expire
	DB.mu.RUnlock()

	if !ok {
		return &Value{
			typ: INTEGER,
			num: -2,
		}
	}

	//kiem tra khoa da duoc set thoi gian hay chua
	if expireTime.Unix() == UNIX_IS_EPOCH {
		return &Value{
			typ: INTEGER,
			num: -1,
		}
	}

	expireSecond := int(time.Until(expireTime).Seconds())

	if expireSecond <= 0 {
		DB.mu.Lock()
		DB.delete(k)
		DB.mu.Unlock()
		return &Value{
			typ: INTEGER,
			num: -2,
		}
	}

	return &Value{
		typ: INTEGER,
		num: expireSecond,
	}

}
