package persistence

import (
	"Clavis/src/store"
	"bufio"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"math"
	"os"
	"path/filepath"
)

var magicBytes = [4]byte{'C', 'L', 'V', 'S'}

const currentVersion uint16 = 1

const maxSnapshotEntries uint32 = 1_000_000

var ErrInvalidSnapshot = errors.New("invalid snapshot")
var ErrChecksumMismatch = errors.New("snapshot checksum mismatch")

type FileHeader struct {
	MagicBytes [4]byte
	Version    uint16
}

type countingReader struct {
	reader io.Reader
	read   int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.read += int64(n)
	return n, err
}

func Save(path string, snapshot store.Snapshot) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, ".snapshot.clv.tmp-*")
	if err != nil {
		return err
	}
	tempName := f.Name()
	committed := false

	defer func() {
		if f != nil {
			_ = f.Close()
		}
		if !committed {
			_ = os.Remove(tempName)
		}
	}()

	buf := bufio.NewWriterSize(f, 64*1024)

	if err = Write(buf, snapshot); err != nil {
		return err
	}

	if err = buf.Flush(); err != nil {
		return err
	}

	if err = f.Sync(); err != nil {
		return err
	}

	if err = f.Close(); err != nil {
		return err
	}
	f = nil

	if err = os.Rename(tempName, path); err != nil {
		return err
	}
	committed = true

	dirFile, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer dirFile.Close()

	if err = dirFile.Sync(); err != nil {
		return err
	}

	return nil
}

func Write(w io.Writer, snapshot store.Snapshot) error {
	if uint64(len(snapshot.Entries)) > uint64(maxSnapshotEntries) {
		return errors.New("snapshot has too many entries")
	}

	hasher := crc32.NewIEEE()
	writer := io.MultiWriter(w, hasher)
	header := FileHeader{
		MagicBytes: magicBytes,
		Version:    currentVersion,
	}

	if err := binary.Write(writer, binary.LittleEndian, header); err != nil {
		return err
	}
	if err := binary.Write(writer, binary.LittleEndian, uint32(len(snapshot.Entries))); err != nil {
		return err
	}

	for _, entry := range snapshot.Entries {
		key := []byte(entry.Key)
		if uint64(len(key)) > math.MaxUint32 {
			return errors.New("snapshot key exceeds maximum encodable length")
		}
		if err := binary.Write(writer, binary.LittleEndian, uint32(len(key))); err != nil {
			return err
		}

		n, err := writer.Write(key)
		if err != nil {
			return err
		}
		if n != len(key) {
			return io.ErrShortWrite
		}

		if uint64(len(entry.Value)) > math.MaxUint32 {
			return errors.New("snapshot entry value exceeds maximum encodable length")
		}
		if err := binary.Write(writer, binary.LittleEndian, uint32(len(entry.Value))); err != nil {
			return err
		}

		n, err = writer.Write(entry.Value)
		if err != nil {
			return err
		}
		if n != len(entry.Value) {
			return io.ErrShortWrite
		}

		if err := binary.Write(writer, binary.LittleEndian, entry.ExpiresAt); err != nil {
			return err
		}
	}
	return binary.Write(w, binary.LittleEndian, hasher.Sum32())
}

func Load(path string) (store.Snapshot, error) {
	file, err := os.Open(path)
	if err != nil {
		return store.Snapshot{}, err
	}
	defer file.Close()
	fileInfo, err := file.Stat()
	if err != nil {
		return store.Snapshot{}, err
	}

	minimumSnapshotSize := int64(binary.Size(FileHeader{})) + 2*int64(binary.Size(uint32(0)))
	if fileInfo.Size() < minimumSnapshotSize {
		return store.Snapshot{}, ErrInvalidSnapshot
	}

	bufReader := bufio.NewReader(file)

	hasher := crc32.NewIEEE()

	bodyReader := &countingReader{reader: bufReader}
	reader := io.TeeReader(bodyReader, hasher)

	var header FileHeader
	if err := binary.Read(reader, binary.LittleEndian, &header); err != nil {
		return store.Snapshot{}, err
	}

	if header.MagicBytes != magicBytes {
		return store.Snapshot{}, errors.New("file header is not valid")
	}
	if header.Version != currentVersion {
		return store.Snapshot{}, errors.New("file version is not valid")
	}

	var entryCount uint32
	if err := binary.Read(reader, binary.LittleEndian, &entryCount); err != nil {
		return store.Snapshot{}, err
	}
	minimumEntrySize := int64(2*binary.Size(uint32(0)) + binary.Size(int64(0)) + 1)
	maximumEntriesByFileSize := (fileInfo.Size() - minimumSnapshotSize) / minimumEntrySize
	if entryCount > maxSnapshotEntries || uint64(entryCount) > uint64(maximumEntriesByFileSize) {
		return store.Snapshot{}, ErrInvalidSnapshot
	}

	entries := make([]store.SnapshotEntry, 0, entryCount)

	for i := uint32(0); i < entryCount; i++ {
		var keyLength uint32
		if err := binary.Read(reader, binary.LittleEndian, &keyLength); err != nil {
			return store.Snapshot{}, err
		}
		if keyLength == 0 || keyLength > store.MaxStringSize {
			return store.Snapshot{}, ErrInvalidSnapshot
		}
		if int64(keyLength) > fileInfo.Size()-bodyReader.read {
			return store.Snapshot{}, ErrInvalidSnapshot
		}

		key, err := readExactBytes(reader, keyLength)
		if err != nil {
			return store.Snapshot{}, err
		}
		var valueLength uint32
		if err := binary.Read(reader, binary.LittleEndian, &valueLength); err != nil {
			return store.Snapshot{}, err
		}
		if valueLength > store.MaxStringSize {
			return store.Snapshot{}, ErrInvalidSnapshot
		}
		if int64(valueLength) > fileInfo.Size()-bodyReader.read {
			return store.Snapshot{}, ErrInvalidSnapshot
		}

		value, err := readExactBytes(reader, valueLength)
		if err != nil {
			return store.Snapshot{}, err
		}

		var expireTime int64
		if err := binary.Read(reader, binary.LittleEndian, &expireTime); err != nil {
			return store.Snapshot{}, err
		}
		entries = append(entries, store.SnapshotEntry{
			Key:       string(key),
			Value:     value,
			ExpiresAt: expireTime,
		})
	}

	computedCheckSum := hasher.Sum32()

	var expectedCheckSum uint32

	if err := binary.Read(bufReader, binary.LittleEndian, &expectedCheckSum); err != nil {
		return store.Snapshot{}, err
	}

	if computedCheckSum != expectedCheckSum {
		return store.Snapshot{}, ErrChecksumMismatch
	}
	if _, err := bufReader.ReadByte(); !errors.Is(err, io.EOF) {
		if err == nil {
			return store.Snapshot{}, ErrInvalidSnapshot
		}
		return store.Snapshot{}, err
	}
	return store.Snapshot{
		Entries: entries,
	}, nil
}

func readExactBytes(r io.Reader, bytesToRead uint32) ([]byte, error) {
	buf := make([]byte, bytesToRead)

	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}
