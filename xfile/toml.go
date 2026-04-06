package xfile

import (
	"github.com/BurntSushi/toml"
	"github.com/msw-x/hill/xerr"
)

func ReadToml(path string, v any) error {
	_, err := toml.DecodeFile(path, v)
	if xerr.As[toml.ParseError](err) {
		err = newErr(ReadToml, path, err)
	}
	return err
}

func WriteToml(path string, v any) error {
	bytes, err := toml.Marshal(v)
	if err == nil {
		err = Write(path, bytes)
	} else {
		err = newErr(WriteToml, path, err)
	}
	return err
}
