package storage

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/danya-dotcom/launch-intervals/dataset"
)

func ReadDataset(path string) (dataset.Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("відкриття %q: %w", path, err)
	}
	data, readErr := dataset.Decode(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return dataset.Dataset{}, fmt.Errorf("читання %q: %w", path, err)
	}
	return data, nil
}

func WriteNew(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення %q: %w", path, err)
	}
	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return fmt.Errorf("запис %q: %w", path, errors.Join(err, os.Remove(path)))
	}
	return nil
}
