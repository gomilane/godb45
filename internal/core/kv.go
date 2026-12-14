package core

import "bytes"

type KV interface {
	Set(key, value []byte) (updated bool, err error)
	Get(key []byte) (value []byte, ok bool, err error)
	Delete(key []byte) (deleted bool, err error)
}

type kv struct {
	store map[string][]byte
}

func NewKV() KV {
	return &kv{
		store: make(map[string][]byte),
	}
}

func (it *kv) Set(key, value []byte) (updated bool, err error) {
	data, ok := it.store[string(key)]
	updated = !ok || !bytes.Equal(data, value)
	if updated {
		it.store[string(key)] = value
	}
	return
}

func (it *kv) Get(key []byte) (value []byte, ok bool, err error) {
	value, ok = it.store[string(key)]
	return
}

func (it *kv) Delete(key []byte) (deleted bool, err error) {
	_, deleted = it.store[string(key)]
	if deleted {
		delete(it.store, string(key))
	}
	return
}
