package xhttpclient

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"time"
)

var ErrTransportIsNonStd = errors.New("transport is not std http.Transport")

func Transport() *http.Transport {
	return http.DefaultTransport.(*http.Transport)
}

func NewTransport() *http.Transport {
	return Transport().Clone()
}

func InitTransport(c *http.Client) (t *http.Transport, err error) {
	if c.Transport == nil {
		c.Transport = NewTransport()
	}
	t = c.Transport.(*http.Transport)
	if t == nil {
		err = ErrTransportIsNonStd
	}
	return
}

func PatchTransport(c *http.Client, f func(*http.Transport)) (err error) {
	var t *http.Transport
	t, err = InitTransport(c)
	if err == nil {
		f(t)
	}
	return
}

type DialContextHook func(_ context.Context, network, addr string,
	_ func(_ context.Context, network, addr string) (net.Conn, error),
) (net.Conn, error)

func SetDialContextHook(c *http.Client, f DialContextHook) error {
	return PatchTransport(c, func(t *http.Transport) {
		if t.DialContext == nil {
			t.DialContext = NewNetDialer().DialContext
		}
		dial := t.DialContext
		t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return f(ctx, network, addr, dial)
		}
	})
}

func SetDialTlsContextHook(c *http.Client, f DialContextHook) error {
	return PatchTransport(c, func(t *http.Transport) {
		if t.DialTLSContext == nil {
			t.DialTLSContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return NewTlsDialer().DialContext(ctx, network, addr)
			}
		}
		dial := t.DialTLSContext
		t.DialTLSContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return f(ctx, network, addr, dial)
		}
	})
}

func NewNetDialer() *net.Dialer {
	return &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}
}

func NewTlsDialer() *tls.Dialer {
	return &tls.Dialer{}
}
