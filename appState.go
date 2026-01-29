package main

import "time"

type AppState struct {
	conf          *Config
	aof           *Aof
	bgSaveRunning bool
	dbCopy        map[string]*Item
	tx            *Transaction
	monitors      []*Client
	serverStart   time.Time
	clientCount   int
	peakMem       int64
}

func NewAppState(config *Config) *AppState {
	state := AppState{
		conf:        config,
		serverStart: time.Now(),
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
