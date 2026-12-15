package core

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestCellSpec(t *testing.T) {

	Convey("Given a Cell instance", t, func() {
		cell := &Cell{
			Type: TypeI64,
			I64:  -2,
		}
		expected := []byte{0xfe, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}

		Convey("When Encode is called", func() {
			data := cell.Encode(nil)
			Convey("The values should be as expected", func() {
				So(data, ShouldEqual, expected)
				So(len(data), ShouldEqual, 8)
				So(data, ShouldEqual, expected)
			})
		})
	})

	Convey("Given a Cell instance", t, func() {
		cell := &Cell{
			Type: TypeStr,
			Str:  []byte("hello"),
		}
		expected := []byte{0x05, 0x00, 0x00, 0x00, 'h', 'e', 'l', 'l', 'o'}

		Convey("When Encode is called", func() {
			data := cell.Encode(nil)
			Convey("The values should be as expected", func() {
				So(data, ShouldEqual, expected)
				So(len(data), ShouldEqual, 9)
				So(data, ShouldEqual, expected)
			})
		})
	})

	Convey("Given a Cell instance", t, func() {
		cell := &Cell{
			Type: TypeI64,
		}
		data := []byte{0xfe, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}

		Convey("When Decode is called", func() {
			out, err := cell.Decode(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldBeNil)
				So(out, ShouldEqual, data[8:])
				So(cell.I64, ShouldEqual, -2)
			})
		})
	})

	Convey("Given a Cell instance", t, func() {
		cell := &Cell{
			Type: TypeStr,
		}
		data := []byte{0x05, 0x00, 0x00, 0x00, 'h', 'e', 'l', 'l', 'o'}

		Convey("When Decode is called", func() {
			out, err := cell.Decode(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldBeNil)
				So(out, ShouldEqual, data[9:])
				So(cell.Str, ShouldEqual, []byte("hello"))
			})
		})
	})

	Convey("Given a Cell instance", t, func() {
		cell := &Cell{
			Type: TypeI64,
		}
		data := []byte{0xfe, 0xff, 0xff, 0xff}

		Convey("When Decode is called", func() {
			out, err := cell.Decode(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNotEnoughData)
				So(out, ShouldBeNil)
			})
		})
	})

	Convey("Given a Cell instance", t, func() {
		cell := &Cell{
			Type: TypeStr,
		}
		data := []byte{0x05, 0x00, 0x00}

		Convey("When Decode is called", func() {
			out, err := cell.Decode(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNotEnoughData)
				So(out, ShouldBeNil)
			})
		})
	})

	Convey("Given a Cell instance", t, func() {
		cell := &Cell{
			Type: TypeStr,
		}
		data := []byte{0x05, 0x00, 0x00, 0x00, 'h', 'e', 'l', 'l'}

		Convey("When Decode is called", func() {
			out, err := cell.Decode(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNotEnoughData)
				So(out, ShouldBeNil)
			})
		})
	})
}
