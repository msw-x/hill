package xlog

type Writer interface {
	Init(Options, func(error)) *Options
	Close()
	Write(Message)
	Error() error
	Stat() Stats
}
