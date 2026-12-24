package core

import (
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestTableSpec(t *testing.T) {

	Convey("Given a table instance", t, func() {
		schema := Schema{
			Table: "users",
			Columns: []Column{
				{Name: "name", Type: TypeStr},
				{Name: "uid", Type: TypeI64},
				{Name: "gid", Type: TypeI64},
			},
			PKey: []int{1, 2},
		}
		table := Table{
			schema: schema,
			kvlog:  NewKV(),
		}
		table.Open()
		defer table.Close()
		defer os.Remove("users.dat")

		Convey("When Select is called on empty table", func() {
			row := schema.NewRow()
			row[1] = Cell{Type: TypeI64, I64: int64(1000)}
			row[2] = Cell{Type: TypeI64, I64: int64(1001)}
			ok, err := table.Select(row)
			Convey("The values should be as expected", func() {
				So(ok, ShouldBeFalse)
				So(err, ShouldBeNil)
			})
		})
	})

	Convey("Given a table instance", t, func() {
		schema := Schema{
			Table: "users",
			Columns: []Column{
				{Name: "name", Type: TypeStr},
				{Name: "uid", Type: TypeI64},
				{Name: "gid", Type: TypeI64},
			},
			PKey: []int{1, 2},
		}
		table := Table{
			schema: schema,
			kvlog:  NewKV(),
		}
		table.Open()
		defer table.Close()
		defer os.Remove("users.dat")

		Convey("When Insert is called", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("root")}
			row[1] = Cell{Type: TypeI64, I64: int64(1000)}
			row[2] = Cell{Type: TypeI64, I64: int64(1001)}
			updated, err := table.Insert(row)

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeTrue)
				So(err, ShouldBeNil)
			})
		})

		Convey("When Select is called", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("root")}
			row[1] = Cell{Type: TypeI64, I64: int64(1000)}
			row[2] = Cell{Type: TypeI64, I64: int64(1001)}
			_, err := table.Upsert(row)
			ok, err := table.Select(row)

			Convey("The values should be as expected", func() {
				So(ok, ShouldBeTrue)
				So(err, ShouldBeNil)
				So(row[0].Str, ShouldEqual, []byte("root"))
				So(row[1].I64, ShouldEqual, int64(1000))
				So(row[2].I64, ShouldEqual, int64(1001))
			})
		})
	})

	Convey("Given a table instance", t, func() {
		schema := Schema{
			Table: "users",
			Columns: []Column{
				{Name: "name", Type: TypeStr},
				{Name: "uid", Type: TypeI64},
				{Name: "gid", Type: TypeI64},
			},
			PKey: []int{1, 2},
		}
		table := Table{
			schema: schema,
			kvlog:  NewKV(),
		}
		table.Open()
		defer table.Close()
		defer os.Remove("users.dat")

		Convey("When Select is called with bad key", func() {
			row := make(Row, 2)
			ok, err := table.Select(row)

			Convey("The values should be as expected", func() {
				So(ok, ShouldBeFalse)
				So(err, ShouldNotBeNil)
			})
		})

		Convey("When Select is called", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("root")}
			row[1] = Cell{Type: TypeI64, I64: int64(1000)}
			row[2] = Cell{Type: TypeI64, I64: int64(1001)}
			_, err := table.Upsert(row)
			ok, err := table.Select(row)

			Convey("The values should be as expected", func() {
				So(ok, ShouldBeTrue)
				So(err, ShouldBeNil)
				So(row[0].Str, ShouldEqual, []byte("root"))
				So(row[1].I64, ShouldEqual, int64(1000))
				So(row[2].I64, ShouldEqual, int64(1001))
			})
		})
	})

	Convey("Given a table instance", t, func() {
		schema := Schema{
			Table: "users",
			Columns: []Column{
				{Name: "name", Type: TypeStr},
				{Name: "uid", Type: TypeI64},
				{Name: "gid", Type: TypeI64},
			},
			PKey: []int{1, 2},
		}
		table := Table{
			schema: schema,
			kvlog:  NewKV(),
		}
		table.Open()
		defer table.Close()
		defer os.Remove("users.dat")

		Convey("When Delete is called with bad key", func() {
			row := make(Row, 2)
			updated, err := table.Delete(row)

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeFalse)
				So(err, ShouldNotBeNil)
			})
		})

		Convey("When Delete is called with invalid key", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("root")}
			row[1] = Cell{Type: TypeI64, I64: int64(100)}
			row[2] = Cell{Type: TypeI64, I64: int64(101)}
			deleted, err := table.Delete(row)

			Convey("The values should be as expected", func() {
				So(deleted, ShouldBeFalse)
				So(err, ShouldBeNil)
			})
		})

		Convey("When Delete is called with valid key", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("root")}
			row[1] = Cell{Type: TypeI64, I64: int64(1000)}
			row[2] = Cell{Type: TypeI64, I64: int64(1001)}
			_, err := table.Upsert(row)
			deleted, err := table.Delete(row)

			Convey("The values should be as expected", func() {
				So(deleted, ShouldBeTrue)
				So(err, ShouldBeNil)
			})
		})
	})

	Convey("Given a table instance", t, func() {
		schema := Schema{
			Table: "users",
			Columns: []Column{
				{Name: "name", Type: TypeStr},
				{Name: "uid", Type: TypeI64},
				{Name: "gid", Type: TypeI64},
			},
			PKey: []int{1, 2},
		}
		table := Table{
			schema: schema,
			kvlog:  NewKV(),
		}
		table.Open()
		defer table.Close()
		defer os.Remove("users.dat")

		Convey("When Update is called with bad key", func() {
			row := make(Row, 2)
			updated, err := table.Update(row)

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeFalse)
				So(err, ShouldNotBeNil)
			})
		})

		Convey("When Update is called with invalid key", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("root")}
			row[1] = Cell{Type: TypeI64, I64: int64(100)}
			row[2] = Cell{Type: TypeI64, I64: int64(101)}
			updated, err := table.Update(row)

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeFalse)
				So(err, ShouldBeNil)
			})
		})

		Convey("When Update is called with valid key", func() {
			row := schema.NewRow()
			row[0] = Cell{Type: TypeStr, Str: []byte("root")}
			row[1] = Cell{Type: TypeI64, I64: int64(1000)}
			row[2] = Cell{Type: TypeI64, I64: int64(1001)}
			_, err := table.Upsert(row)
			row[0] = Cell{Type: TypeStr, Str: []byte("admin")}
			updated, err := table.Update(row)

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeTrue)
				So(err, ShouldBeNil)
			})
		})
	})
}
