package xhttptrace

import (
	"net"
	"time"
)

type ConnSlot struct {
	OnOpened  func(net.Conn, time.Duration, error)
	OnRead    func([]byte)
	OnReaded  func([]byte, time.Duration, error)
	OnWrite   func([]byte)
	OnWritten func([]byte, time.Duration, error)
	OnClose   func()
	OnClosed  func(time.Duration, error)
}

func (o ConnSlot) Opened(c net.Conn, t time.Duration, err error) {
	if o.OnOpened != nil {
		o.OnOpened(c, t, err)
	}
}

func (o ConnSlot) Read(b []byte) {
	if o.OnRead != nil {
		o.OnRead(b)
	}
}

func (o ConnSlot) Readed(b []byte, t time.Duration, err error) {
	if o.OnReaded != nil {
		o.OnReaded(b, t, err)
	}
}

func (o ConnSlot) Write(b []byte) {
	if o.OnWrite != nil {
		o.OnWrite(b)
	}
}

func (o ConnSlot) Written(b []byte, t time.Duration, err error) {
	if o.OnWritten != nil {
		o.OnWritten(b, t, err)
	}
}

func (o ConnSlot) Close() {
	if o.OnClose != nil {
		o.OnClose()
	}
}

func (o ConnSlot) Closed(t time.Duration, err error) {
	if o.OnClosed != nil {
		o.OnClosed(t, err)
	}
}
