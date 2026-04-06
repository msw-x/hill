package xfile

import "encoding/json"

func ReadJson(path string, v any) error {
	bytes, err := Read(path)
	if err == nil {
		err = json.Unmarshal(bytes, v)
	}
	return err
}

func WriteJson(path string, v any) error {
	bytes, err := json.Marshal(v)
	if err == nil {
		err = Write(path, bytes)
	}
	return err
}
