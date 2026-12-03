package persistence

import (
	"Clavis/src/resp"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

type AOFRecord struct {
	Command   string
	Args      [][]byte
	ExpiresAt int64
}

var aofMu sync.Mutex

func AppendAOF(path string, record AOFRecord) error {

	args, err := encodeAOFRecord(record)
	if err != nil {
		return err
	}

	frames, err := resp.NewRespService().SerializeBulkArray(args)
	if err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		return err
	}

	logFile, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	defer logFile.Close()

	aofMu.Lock()
	defer aofMu.Unlock()

	for _, frame := range frames {
		if _, err := logFile.Write(frame); err != nil {
			return err
		}
	}

	return logFile.Sync()
}

func encodeAOFRecord(record AOFRecord) ([][]byte, error) {
	if record.Command == "SET" && record.ExpiresAt != 0 {
		if len(record.Args) != 2 {
			return [][]byte{}, errors.New("SET requires key and value")
		}
		return [][]byte{
			[]byte("SETAT"),
			record.Args[0],
			record.Args[1],
			[]byte(strconv.FormatInt(record.ExpiresAt, 10)),
		}, nil
	}

	return append([][]byte{[]byte(record.Command)}, record.Args...), nil
}
