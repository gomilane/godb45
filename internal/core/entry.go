package core

import (
	"encoding/binary"
	"io"
)

type Entry struct {
	key   []byte
	value []byte
}

func (it *Entry) Encode() (data []byte) {
	size := 4 + 4 + len(it.key) + len(it.value)
	data = make([]byte, size)
	binary.LittleEndian.PutUint32(data[0:4], uint32(len(it.key)))
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(it.value)))
	copy(data[8:], it.key)
	copy(data[8+len(it.key):], it.value)
	return
}

func (it *Entry) Decode(r io.Reader) (err error) {
	header := make([]byte, 8)
	_, err = io.ReadFull(r, header)
	if err != nil {
		return
	}

	keySize := binary.LittleEndian.Uint32(header[0:4])
	valueSize := binary.LittleEndian.Uint32(header[4:8])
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

	return
}
