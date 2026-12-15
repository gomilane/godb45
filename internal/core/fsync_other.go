//go:build !unix

package core

import "os"

func openFileSync(file string) (fp *os.File, err error) {
	fp, err = os.OpenFile(file, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		fp = nil
	}

	return
}
