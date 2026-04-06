package xfile

import "gopkg.in/yaml.v3"

func ReadYaml(path string, v any) error {
	bytes, err := Read(path)
	if err == nil {
		err = yaml.Unmarshal(bytes, v)
		if err != nil {
			err = newErr(ReadYaml, path, err)
		}
	}
	return err
}

func WriteYaml(path string, v any) error {
	bytes, err := yaml.Marshal(v)
	if err == nil {
		err = Write(path, bytes)
	} else {
		err = newErr(WriteYaml, path, err)
	}
	return err
}
