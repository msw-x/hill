package xerr

type Diode struct {
	err error
}

func (o *Diode) Set(err error) error {
	if err != nil {
		o.err = err
	}
	return o.err
}

func (o *Diode) Get() error {
	return o.err
}
