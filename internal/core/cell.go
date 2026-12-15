package core

import (
	"encoding/binary"
	"errors"
)

type CellType uint8

const (
	TypeI64 CellType = iota
	TypeStr
)

var ErrNotEnoughData = errors.New("not enough data to decode")

type Cell struct {
	Type CellType
	I64  int64
	Str  []byte
}

func (it *Cell) Encode(in []byte) (out []byte) {
	switch it.Type {
	case TypeI64:
		out = binary.LittleEndian.AppendUint64(in, uint64(it.I64))
	case TypeStr:
		out = binary.LittleEndian.AppendUint32(in, uint32(len(it.Str)))
		out = append(out, it.Str...)
	default:
		panic("unsupported cell type")
	}
	return
}

func (it *Cell) Decode(in []byte) (out []byte, err error) {
	switch it.Type {
	case TypeI64:
		if len(in) < 8 {
			err = ErrNotEnoughData
			return
		}
		it.I64 = int64(binary.LittleEndian.Uint64(in[0:8]))
		out = in[8:]
	case TypeStr:
		if len(in) < 4 {
			err = ErrNotEnoughData
			return
		}
		size := binary.LittleEndian.Uint32(in[0:4])
		if len(in) < 4+int(size) {
			err = ErrNotEnoughData
			return
		}
		it.Str = make([]byte, size)
		copy(it.Str, in[4:4+size])
		out = in[4+size:]
	default:
		panic("unsupported cell type")
	}
	return
}
