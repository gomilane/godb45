package core

import (
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestLogSpec(t *testing.T) {

	Convey("Given a Log instance", t, func() {
		filename := "log.dat"
		l := &Log{}
		Convey("When Open is called with a valid filename", func() {
			err := l.Open(filename)
			defer l.Close()
			defer os.Remove(filename)
			Convey("The values should be as expected", func() {
				So(err, ShouldBeNil)
			})
		})
	})

	Convey("Given a Log instance", t, func() {
		filename := "/root/log.dat"
		l := &Log{}
		Convey("When Open is called with an invalid filename", func() {
			err := l.Open(filename)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})

	Convey("Given a Log instance", t, func() {
		filename := "log1.dat"
		l := &Log{}
		l.Open(filename)
		defer l.Close()
		defer os.Remove(filename)
		Convey("When Read is called with an empty file", func() {
			eof, err := l.Read(&Entry{})
			Convey("The values should be as expected", func() {
				So(err, ShouldBeNil)
				So(eof, ShouldBeTrue)
			})
		})
	})

}
