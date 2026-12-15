package jsonfile

import (
	"encoding/json"
	"io"
	"os"
)

func Read[T any](r io.Reader) (*T, error) {
	var data T
	if err := json.NewDecoder(r).Decode(&data); err != nil {
		return nil, err
	}

	return &data, nil
}

func ReadFromFile[T any](path string) (*T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return Read[T](f)
}

func Write[T any](r io.Writer, data T) error {
	return json.NewEncoder(r).Encode(data)
}

func WriteToFile[T any](path string, data T) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return Write(f, data)
}
