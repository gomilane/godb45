package core

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSchemaSpec(t *testing.T) {

	Convey("Given a Schema instance", t, func() {
		schema := &Schema{
			Table: "users",
			Columns: []Column{
				{Name: "name", Type: TypeStr},
				{Name: "uid", Type: TypeI64},
				{Name: "gid", Type: TypeI64},
			},
			PKey: []int{1, 2},
		}

		Convey("When NewRow is called", func() {
			row := schema.NewRow()
			Convey("The values should be as expected", func() {
				So(len(row), ShouldEqual, len(schema.Columns))
			})
		})

		Convey("When EncodeKey is called with wrong columns", func() {
			row := make(Row, 2)
			_, err := schema.EncodeKey(row)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrBadColumnsCount)
			})
		})

		Convey("When EncodeKey is called", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("alice")}
			row[1] = Cell{Type: TypeI64, I64: int64(1000)}
			row[2] = Cell{Type: TypeI64, I64: int64(1001)}
			key, err := schema.EncodeKey(row)
			data := []byte{'u', 's', 'e', 'r', 's', 0, 0xe8, 0x03, 0, 0, 0, 0, 0, 0, 0xe9, 0x03, 0, 0, 0, 0, 0, 0}
			Convey("The values should be as expected", func() {
				So(err, ShouldBeNil)
				So(key, ShouldEqual, data)
			})
		})

		Convey("When DecodeKey is called with invalid data", func() {
			data := []byte{'u', 's', 'e', 'r', 's'}
			_, err := schema.DecodeKey(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrInvalidKey)
			})
		})

		Convey("When DecodeKey is called with insufficient data", func() {
			data := []byte{'u', 's', 'e', 'r', 's', 0, 0xe8}
			_, err := schema.DecodeKey(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNotEnoughData)
			})
		})

		Convey("When DecodeKey is called with trailing garbage", func() {
			data := []byte{'u', 's', 'e', 'r', 's', 0, 0xe8, 0x03, 0, 0, 0, 0, 0, 0, 0xe9, 0x03, 0, 0, 0, 0, 0, 0, 0, 0}
			_, err := schema.DecodeKey(data)

			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrTrailingGarbage)
			})
		})

		Convey("When EncodeValue is called", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("alice")}
			row[1] = Cell{Type: TypeI64, I64: int64(1000)}
			row[2] = Cell{Type: TypeI64, I64: int64(1001)}
			value, err := schema.EncodeValue(row)
			data := []byte{0x05, 0, 0, 0, 'a', 'l', 'i', 'c', 'e'}
			Convey("The values should be as expected", func() {
				So(err, ShouldBeNil)
				So(value, ShouldEqual, data)
			})
		})

		Convey("When DecodeValue is called", func() {
			data := []byte{0x05, 0, 0, 0, 'a', 'l', 'i', 'c', 'e'}
			row, err := schema.DecodeValue(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldBeNil)
				So(row[0], ShouldEqual, Cell{Type: TypeStr, Str: []byte("alice")})
			})
		})

		Convey("When DecodeValue is called with insufficient data", func() {
			data := []byte{0x05, 0, 0, 0, 'a', 'l', 'i', 'c'}
			_, err := schema.DecodeValue(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNotEnoughData)
			})
		})		

		Convey("When DecodeValue is called with trailing garbage", func() {
			data := []byte{0x05, 0, 0, 0, 'a', 'l', 'i', 'c', 'e', 0}
			_, err := schema.DecodeValue(data)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrTrailingGarbage)
			})
		})		
	})

	Convey("Given a Schema instance without a primary key", t, func() {
		schema := &Schema{
			Table: "users",
			Columns: []Column{
				{Name: "name", Type: TypeStr},
				{Name: "uid", Type: TypeI64},
				{Name: "gid", Type: TypeI64},
			},
		}

		Convey("When EncodeKey is called", func() {
			row := schema.NewRow()
			_, err := schema.EncodeKey(row)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNoPrimaryKey)
			})
		})

		Convey("When EncodeValue is called", func() {
			row := schema.NewRow()
			_, err := schema.EncodeValue(row)
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNoPrimaryKey)
			})
		})		

		Convey("When DecodeKey is called", func() {
			_, err := schema.DecodeKey([]byte{})
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNoPrimaryKey)
			})
		})		

		Convey("When DecodeValue is called", func() {
			_, err := schema.DecodeValue([]byte{})
			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, ErrNoPrimaryKey)
			})
		})
	})

}
