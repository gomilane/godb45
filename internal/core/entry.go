package core

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
)

var ErrChecksumMismatch = errors.New("checksum mismatch")

type Entry struct {
	key     []byte
	value   []byte
	deleted bool
}

func (it *Entry) Encode() (data []byte) {
	if it.deleted {
		size := 4 + 1 + 4 + len(it.key) + len(it.value)
		data = make([]byte, size)
		data[4] = 1
		binary.LittleEndian.PutUint32(data[5:9], uint32(len(it.key)))
		copy(data[9:], it.key)
	} else {
		size := 4 + 1 + 4 + 4 + len(it.key) + len(it.value)
		data = make([]byte, size)
		binary.LittleEndian.PutUint32(data[5:9], uint32(len(it.key)))
		binary.LittleEndian.PutUint32(data[9:13], uint32(len(it.value)))
		copy(data[13:], it.key)
		copy(data[13+len(it.key):], it.value)
	}
	binary.LittleEndian.PutUint32(data[0:4], crc32.ChecksumIEEE(data[4:]))
	return
}

func (it *Entry) Decode(r io.Reader) (err error) {
	header := make([]byte, 9)
	_, err = io.ReadFull(r, header)
	if err != nil {
		return
	}

	crc := binary.LittleEndian.Uint32(header[0:4])

	h := crc32.NewIEEE()
	h.Write(header[4:])

	it.deleted = header[4] == 1
	keySize := binary.LittleEndian.Uint32(header[5:9])
	if it.deleted {
		it.key = make([]byte, keySize)
		_, err = io.ReadFull(r, it.key)
		if err != nil {
			return
		}
		h.Write(it.key)
	} else {
		header = make([]byte, 4)
		_, err = io.ReadFull(r, header)
		if err != nil {
			return
		}
		h.Write(header[0:4])

		valueSize := binary.LittleEndian.Uint32(header[0:4])
		it.key = make([]byte, keySize)
		it.value = make([]byte, valueSize)

		_, err = io.ReadFull(r, it.key)
		if err != nil {
			return
		}
		h.Write(it.key)

		_, err = io.ReadFull(r, it.value)
		if err != nil {
			return
		}
		h.Write(it.value)
	}

	if crc != h.Sum32() {
		return ErrChecksumMismatch
	}

	return
}
