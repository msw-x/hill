package xhttptrace

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/msw-x/hill/xhttp/xhttpclient"
)

type Conn interface {
	Opened(net.Conn, time.Duration, error)
	Read([]byte)
	Readed([]byte, time.Duration, error)
	Write([]byte)
	Written([]byte, time.Duration, error)
	Close()
	Closed(time.Duration, error)
}

type OpenConn func(addr string) Conn

func Tcp(c *http.Client, n OpenConn) error {
	return setConnHook(c, n, xhttpclient.SetDialContextHook)
}

func Tls(c *http.Client, n OpenConn) error {
	return setConnHook(c, n, xhttpclient.SetDialTlsContextHook)
}

func setConnHook(c *http.Client, n OpenConn, f func(*http.Client, xhttpclient.DialContextHook) error) error {
	return f(c, func(ctx context.Context, network, addr string,
		dial func(_ context.Context, network, addr string) (net.Conn, error),
	) (net.Conn, error) {
		hook := connHook{f: n(addr)}
		return hook.Dial(ctx, network, addr, dial)
	})
}
