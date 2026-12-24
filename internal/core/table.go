package core

import (
	"fmt"
	"slices"
)

type CRUD interface {
	Open() (err error)
	Close() (err error)
	Select(row Row) (ok bool, err error)
	Insert(row Row) (updated bool, err error)
	Upsert(row Row) (updated bool, err error)
	Update(row Row) (updated bool, err error)
	Delete(row Row) (deleted bool, err error)
}

type Table struct {
	schema Schema
	kvlog  KVLog
}

func (it *Table) Open() (err error) {
	name := fmt.Sprintf("%s.dat", it.schema.Table)
	err = it.kvlog.Open(name)
	return
}

func (it *Table) Close() (err error) {
	err = it.kvlog.Close()
	return
}

func (it *Table) Select(row Row) (ok bool, err error) {
	key, err := it.schema.EncodeKey(row)
	if err != nil {
		return
	}
	var value []byte
	value, ok, err = it.kvlog.Get(key)
	if err != nil || !ok {
		return
	}
	var rval Row
	rval, err = it.schema.DecodeValue(value)
	if err != nil {
		ok = false
		return
	}
	for col := range it.schema.Columns {
		if slices.Contains(it.schema.PKey, col) {
			continue
		}
		row[col] = rval[col]
	}
	return
}

func (it *Table) Insert(row Row) (updated bool, err error) {
	key, err := it.schema.EncodeKey(row)
	if err != nil {
		return
	}
	value, err := it.schema.EncodeValue(row)
	if err != nil {
		return
	}
	updated, err = it.kvlog.SetEx(key, value, ModeInsert)
	return
}

func (it *Table) Upsert(row Row) (updated bool, err error) {
	key, err := it.schema.EncodeKey(row)
	if err != nil {
		return
	}
	value, err := it.schema.EncodeValue(row)
	if err != nil {
		return
	}
	updated, err = it.kvlog.SetEx(key, value, ModeUpsert)
	return
}

func (it *Table) Update(row Row) (updated bool, err error) {
	key, err := it.schema.EncodeKey(row)
	if err != nil {
		return
	}
	value, err := it.schema.EncodeValue(row)
	if err != nil {
		return
	}
	updated, err = it.kvlog.SetEx(key, value, ModeUpdate)
	return
}

func (it *Table) Delete(row Row) (deleted bool, err error) {
	key, err := it.schema.EncodeKey(row)
	if err != nil {
		return
	}
	deleted, err = it.kvlog.Delete(key)
	return
}
