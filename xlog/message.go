package xlog

import "time"

type Message struct {
	Time  time.Time
	GoID  int
	Level Level
	Name  string
	Text  string
}
