package core

import (
	"errors"
	"slices"
)

var ErrBadColumnsCount = errors.New("bad columns")
var ErrNoPrimaryKey = errors.New("no primary key")
var ErrInvalidKey = errors.New("invalid key")
var ErrTrailingGarbage = errors.New("trailing garbage after decoding")

type Column struct {
	Name string
	Type CellType
}

type Schema struct {
	Table   string
	Columns []Column
	PKey    []int
}

type Row []Cell

func (it *Schema) NewRow() (row Row) {
	row = make(Row, len(it.Columns))
	return
}

func (it *Schema) EncodeKey(r Row) (key []byte, err error) {
	if len(r) != len(it.Columns) {
		err = ErrBadColumnsCount
		return
	}

	if len(it.PKey) == 0 {
		err = ErrNoPrimaryKey
		return
	}

	key = append(key, []byte(it.Table)...)
	key = append(key, 0)
	for _, idx := range it.PKey {
		cell := r[idx]
		key = cell.Encode(key)
	}
	return
}

func (it *Schema) EncodeValue(r Row) (value []byte, err error) {
	if len(r) != len(it.Columns) {
		err = ErrBadColumnsCount
		return
	}

	if len(it.PKey) == 0 {
		err = ErrNoPrimaryKey
		return
	}

	for idx, cell := range r {
		if slices.Contains(it.PKey, idx) {
			continue
		}

		value = cell.Encode(value)
	}

	return
}

func (it *Schema) DecodeKey(key []byte) (row Row, err error) {
	if len(it.PKey) == 0 {
		err = ErrNoPrimaryKey
		return
	}

	if len(key) < len(it.Table)+1 || string(key[:len(it.Table)+1]) != it.Table+string([]byte{0}) {
		err = ErrInvalidKey
		return
	}

	key = key[len(it.Table)+1:]

	row = it.NewRow()
	for _, idx := range it.PKey {
		cell := &row[idx]
		cell.Type = it.Columns[idx].Type
		key, err = cell.Decode(key)
		if err != nil {
			return
		}
	}

	if len(key) != 0 {
		err = ErrTrailingGarbage
		return
	}

	return
}

func (it *Schema) DecodeValue(value []byte) (row Row, err error) {
	if len(it.PKey) == 0 {
		err = ErrNoPrimaryKey
		return
	}

	row = it.NewRow()
	for idx := range it.Columns {
		if slices.Contains(it.PKey, idx) {
			continue
		}

		cell := &row[idx]
		cell.Type = it.Columns[idx].Type
		value, err = cell.Decode(value)
		if err != nil {
			return
		}
	}

	if len(value) != 0 {
		err = ErrTrailingGarbage
		return
	}

	return
}
