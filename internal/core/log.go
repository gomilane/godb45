package core

import (
	"io"
	"os"
)

type Log struct {
	fp *os.File
}

func (it *Log) Open(path string) (err error) {
	it.fp, err = openFileSync(path)
	return
}

func (it *Log) Close() (err error) {
	err = it.fp.Close()
	return
}

func (it *Log) Write(e *Entry) (err error) {
	data := e.Encode()
	_, err = it.fp.Write(data)
	if err != nil {
		return
	}
	err = it.fp.Sync()
	return
}

func (it *Log) Read(e *Entry) (eof bool, err error) {
	err = e.Decode(it.fp)
	if err == io.EOF {
		eof = true
		err = nil
	}
	return
}
