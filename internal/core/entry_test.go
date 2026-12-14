package core

import (
	"bytes"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestEntrySpec(t *testing.T) {

	Convey("Given an Entry instance", t, func() {
		entry := &Entry{
			key:   []byte("key"),
			value: []byte("value"),
		}
		expected := []byte{0x03, 0x00, 0x00, 0x00, 0x05, 0x00, 0x00, 0x00, 'k', 'e', 'y', 'v', 'a', 'l', 'u', 'e'}

		Convey("When Encode is called", func() {
			data := entry.Encode()
			Convey("The values should be as expected", func() {
				So(data, ShouldEqual, expected)
			})
		})
	})

	Convey("Given an Entry instance", t, func() {
		entry := &Entry{
			key:   []byte("key"),
			value: []byte("value"),
		}
		data := []byte{0x03, 0x00, 0x00, 0x00, 0x05, 0x00, 0x00, 0x00, 'k', 'e', 'y', 'v', 'a', 'l', 'u', 'e'}

		Convey("When Decode is called", func() {
			r := bytes.NewReader(data)
			err := entry.Decode(r)
			Convey("The values should be as expected", func() {
				So(err, ShouldBeNil)
				So(entry.key, ShouldEqual, []byte("key"))
				So(entry.value, ShouldEqual, []byte("value"))
			})
		})
	})

	Convey("Given an Entry instance", t, func() {
		entry := &Entry{
			key:   []byte("key"),
			value: []byte("value"),
		}
		data := []byte{0x03, 0x00, 0x00, 0x00, 0x05}

		Convey("When Decode is called", func() {
			r := bytes.NewReader(data)
			err := entry.Decode(r)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})

	Convey("Given an Entry instance", t, func() {
		entry := &Entry{
			key:   []byte("key"),
			value: []byte("value"),
		}
		data := []byte{0x03, 0x00, 0x00, 0x00, 0x05, 0x00, 0x00, 0x00, 'k'}

		Convey("When Decode is called", func() {
			r := bytes.NewReader(data)
			err := entry.Decode(r)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})

	Convey("Given an Entry instance", t, func() {
		entry := &Entry{
			key:   []byte("key"),
			value: []byte("value"),
		}
		data := []byte{0x03, 0x00, 0x00, 0x00, 0x05, 0x00, 0x00, 0x00, 'k', 'e', 'y', 'v', 'a'}

		Convey("When Decode is called", func() {
			r := bytes.NewReader(data)
			err := entry.Decode(r)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})

}
