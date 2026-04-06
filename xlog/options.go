package xlog

import "time"

type Options struct {
	Enable     bool
	Level      Level
	EnableGoID bool
	EnableStat bool
	TsFormat   string
	GoIDSpace  string
	GoIDWidth  int
	TextLimit  int
	Location   *time.Location
	SyncMode   bool
	Capacity   int
	LiteClose  bool

	onApply func()
}

func (o *Options) SetDefault() *Options {
	*o = Options{}
	o.Enable = true
	o.Level = LevelInfo
	o.TsFormat = "02-Jan 15:04:05.000"
	o.GoIDSpace = " "
	o.GoIDWidth = 3
	o.TextLimit = 2048
	o.Capacity = 10000
	return o
}

func (o *Options) SetEnable(v bool) *Options {
	o.Enable = v
	o.Apply()
	return o
}

func (o *Options) SetLevel(v Level) *Options {
	o.Level = v
	o.Apply()
	return o
}

func (o *Options) SetEnableGoID(v bool) *Options {
	o.EnableGoID = v
	o.Apply()
	return o
}

func (o *Options) SetEnableStat(v bool) *Options {
	o.EnableStat = v
	o.Apply()
	return o
}

func (o *Options) SetTsFormat(v string) *Options {
	o.TsFormat = v
	o.Apply()
	return o
}

func (o *Options) SetTextLimit(v int) *Options {
	o.TextLimit = v
	o.Apply()
	return o
}

func (o *Options) SetLocation(v *time.Location) *Options {
	o.Location = v
	o.Apply()
	return o
}

func (o *Options) SetSyncMode(v bool) *Options {
	o.SyncMode = v
	o.Apply()
	return o
}

func (o *Options) SetCapacity(v int) *Options {
	o.Capacity = v
	o.Apply()
	return o
}

func (o *Options) Apply() {
	if o.onApply != nil {
		o.onApply()
	}
}

func (o Options) Allow(v Level) bool {
	return o.Enable && o.Level != LevelNone && v >= o.Level
}

func CloneOptions(v Options) Options {
	v.EnableStat = false
	return v
}
