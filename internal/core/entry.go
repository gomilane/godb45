package core

import (
	"encoding/binary"
	"io"
)

type Entry struct {
	key     []byte
	value   []byte
	deleted bool
}

func (it *Entry) Encode() (data []byte) {
	if it.deleted {
		size := 1 + 4 + len(it.key) + len(it.value)
		data = make([]byte, size)
		data[0] = 1
		binary.LittleEndian.PutUint32(data[1:5], uint32(len(it.key)))
		copy(data[5:], it.key)
	} else {
		size := 1 + 4 + 4 + len(it.key) + len(it.value)
		data = make([]byte, size)
		binary.LittleEndian.PutUint32(data[1:5], uint32(len(it.key)))
		binary.LittleEndian.PutUint32(data[5:9], uint32(len(it.value)))
		copy(data[9:], it.key)
		copy(data[9+len(it.key):], it.value)
	}

	return
}

func (it *Entry) Decode(r io.Reader) (err error) {
	header := make([]byte, 5)
	_, err = io.ReadFull(r, header)
	if err != nil {
		return
	}

	it.deleted = header[0] == 1
	keySize := binary.LittleEndian.Uint32(header[1:5])
	if it.deleted {
		it.key = make([]byte, keySize)
		_, err = io.ReadFull(r, it.key)
	} else {
		header = make([]byte, 4)
		_, err = io.ReadFull(r, header)
		if err != nil {
			return
		}
		valueSize := binary.LittleEndian.Uint32(header[0:4])
		it.key = make([]byte, keySize)
		it.value = make([]byte, valueSize)

		_, err = io.ReadFull(r, it.key)
		if err != nil {
			return
		}

		_, err = io.ReadFull(r, it.value)
		if err != nil {
			return
		}
	}

	return
}
