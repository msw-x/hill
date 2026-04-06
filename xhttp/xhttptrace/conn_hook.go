package xhttptrace

import (
	"context"
	"net"

	"github.com/msw-x/hill/xtime"
)

type connHook struct {
	net.Conn
	f Conn
}

func (o connHook) Dial(ctx context.Context, network, addr string,
	dial func(_ context.Context, network, addr string) (net.Conn, error),
) (conn net.Conn, err error) {
	t := xtime.NewChrono()
	conn, err = dial(ctx, network, addr)
	o.f.Opened(conn, t.Time(), err)
	if err == nil {
		o.Conn = conn
		conn = o
	}
	return
}

func (o connHook) Read(b []byte) (n int, err error) {
	o.f.Read(b)
	t := xtime.NewChrono()
	n, err = o.Conn.Read(b)
	o.f.Readed(b[:n], t.Time(), err)
	return
}

func (o connHook) Write(b []byte) (n int, err error) {
	o.f.Write(b)
	t := xtime.NewChrono()
	n, err = o.Conn.Write(b)
	o.f.Written(b[:n], t.Time(), err)
	return
}

func (o connHook) Close() (err error) {
	o.f.Close()
	t := xtime.NewChrono()
	err = o.Conn.Close()
	o.f.Closed(t.Time(), err)
	return
}
