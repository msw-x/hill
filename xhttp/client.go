package xhttp

import (
	"errors"
	"net/http"
)

type Client struct {
	C *http.Client
}

func NewClient() *Client {
	o := new(Client)
	o.C = new(http.Client)
	return o
}

func (o *Client) Transport() (t *http.Transport, err error) {
	if o.C.Transport == nil {
		//o.C.Transport = xhttpclient.NewTransport()
	}
	t = o.C.Transport.(*http.Transport)
	if t == nil {
		err = errors.New("invalid transport")
	}
	return
}

/*
func (o *Client) Request(method string, url string) *Performer {
	return &Performer{
		Request: Request{
			Method: method,
			Url:    o.Url(url),
		},
		c:      o.c,
		trace:  o.trace,
		errors: o.errors,
	}
}
*/

/*
func (o *Client) Get(url string) *Performer {
	return o.Request(http.MethodGet, url)
}

func (o *Client) Post(url string) *Performer {
	return o.Request(http.MethodPost, url)
}

func (o *Client) Put(url string) *Performer {
	return o.Request(http.MethodPut, url)
}

func (o *Client) Delete(url string) *Performer {
	return o.Request(http.MethodDelete, url)
}
*/
/*
xhttp.Client{
	Client: nil,
	Context: ctx,
	Path: "ya.ru",
	Proxy: "http://localhost:8000"
}.New()
*/
