package core

import "bytes"

type UpdateMode uint8

const (
	ModeUpsert UpdateMode = iota // insert or update
	ModeInsert                   // insert only
	ModeUpdate                   // update only
)

type KVLog interface {
	Open(path string) (err error)
	Set(key, value []byte) (updated bool, err error)
	Get(key []byte) (value []byte, ok bool, err error)
	Delete(key []byte) (deleted bool, err error)
	Close() (err error)
	SetEx(key, value []byte, mode UpdateMode) (updated bool, err error)
}

type kv struct {
	store map[string][]byte
	log   *Log
}

func NewKV() KVLog {
	return &kv{
		store: make(map[string][]byte),
		log:   &Log{},
	}
}

func (it *kv) Set(key, value []byte) (updated bool, err error) {
	updated, err = it.SetEx(key, value, ModeUpsert)
	return
}

func (it *kv) Get(key []byte) (value []byte, ok bool, err error) {
	value, ok = it.store[string(key)]
	return
}

func (it *kv) Delete(key []byte) (deleted bool, err error) {
	_, deleted = it.store[string(key)]
	if deleted {
		e := &Entry{
			key:     key,
			deleted: true,
		}
		err = it.log.Write(e)
		if err != nil {
			return
		}
		delete(it.store, string(key))
	}
	return
}

func (it *kv) Open(path string) (err error) {
	err = it.log.Open(path)
	eof := false
	for {
		e := &Entry{}
		eof, err = it.log.Read(e)
		if err != nil {
			return
		}
		if eof {
			break
		}
		if e.deleted {
			delete(it.store, string(e.key))
		} else {
			it.store[string(e.key)] = e.value
		}
	}
	return
}

func (it *kv) Close() (err error) {
	err = it.log.Close()
	return
}

func (it *kv) SetEx(key, value []byte, mode UpdateMode) (updated bool, err error) {
	data, ok := it.store[string(key)]
	switch mode {
	case ModeInsert:
		updated = !ok
	case ModeUpdate:
		updated = ok && !bytes.Equal(data, value)
	case ModeUpsert:
		updated = !ok || !bytes.Equal(data, value)
	default:
		return
	}

	if updated {
		e := &Entry{
			key:     key,
			value:   value,
			deleted: false,
		}
		err = it.log.Write(e)
		if err != nil {
			return
		}
		it.store[string(key)] = value
	}
	return
}
