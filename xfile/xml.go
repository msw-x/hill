package xfile

import "encoding/xml"

func ReadXml(path string, v any) error {
	bytes, err := Read(path)
	if err == nil {
		err = xml.Unmarshal(bytes, v)
		if err != nil {
			err = newErr(ReadXml, path, err)
		}
	}
	return err
}

func WriteXml(path string, v any) error {
	bytes, err := xml.Marshal(v)
	if err == nil {
		err = Write(path, bytes)
	} else {
		err = newErr(WriteXml, path, err)
	}
	return err
}
