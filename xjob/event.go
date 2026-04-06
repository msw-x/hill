package xjob

import "time"

type Event int

const (
	_ Event = iota
	Cancel
	_
	Close
	Closed
	Start
	Started
	Finish
	Finished
)

func (o Event) String() string {
	switch o {
	case Cancel:
		return "cancel"
	case Close:
		return "close"
	case Closed:
		return "closed"
	case Start:
		return "start"
	case Started:
		return "started"
	case Finish:
		return "finish"
	case Finished:
		return "finished"
	default:
		return ""
	}
}

type OnEvent func(Event, time.Duration)
