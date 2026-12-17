package core

import (
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestKVSpec(t *testing.T) {
	filename := "test.dat"

	Convey("Given an KV instance", t, func() {
		kv := NewKV()
		kv.Open(filename)
		defer kv.Close()
		defer os.Remove(filename)
		kv.Set([]byte("key"), []byte("value"))

		Convey("When Get is called with an existing key", func() {
			data, ok, err := kv.Get([]byte("key"))

			Convey("The values should be as expected", func() {
				So(data, ShouldResemble, []byte("value"))
				So(ok, ShouldBeTrue)
				So(err, ShouldBeNil)
			})
		})

		Convey("When Get is called with an non-existing key", func() {
			data, ok, err := kv.Get([]byte("non-existing"))

			Convey("The values should be as expected", func() {
				So(data, ShouldResemble, []byte(nil))
				So(ok, ShouldBeFalse)
				So(err, ShouldBeNil)
			})
		})
	})

	Convey("Given an KV instance", t, func() {
		kv := NewKV()
		kv.Open(filename)
		defer kv.Close()
		defer os.Remove(filename)
		kv.Set([]byte("key"), []byte("value"))

		Convey("When Set is called with an existing key", func() {
			updated, err := kv.Set([]byte("key"), []byte("new-value"))

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeTrue)
				So(err, ShouldBeNil)
			})
		})

		Convey("When Set is called with an non-existing key", func() {
			updated, err := kv.Set([]byte("non-existing"), []byte("value"))

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeTrue)
				So(err, ShouldBeNil)
			})
		})

		Convey("When SetEx is called with an existing key", func() {
			updated, err := kv.SetEx([]byte("key"), []byte("value"), ModeInsert)

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeFalse)
				So(err, ShouldBeNil)
			})
		})	
		
		Convey("When SetEx is called with non existing key", func() {
			updated, err := kv.SetEx([]byte("key1"), []byte("value"), ModeUpdate)

			Convey("The values should be as expected", func() {
				So(updated, ShouldBeFalse)
				So(err, ShouldBeNil)
			})
		})			
	})

	Convey("Given an KV instance", t, func() {
		kv := NewKV()
		kv.Open(filename)
		defer kv.Close()
		defer os.Remove(filename)
		kv.Set([]byte("key"), []byte("value"))

		Convey("When Delete is called with an existing key", func() {
			deleted, err := kv.Delete([]byte("key"))

			Convey("The values should be as expected", func() {
				So(deleted, ShouldBeTrue)
				So(err, ShouldBeNil)
			})
		})

		Convey("When Delete is called with an non-existing key", func() {
			deleted, err := kv.Delete([]byte("non-existing"))

			Convey("The values should be as expected", func() {
				So(deleted, ShouldBeFalse)
				So(err, ShouldBeNil)
			})
		})
	})

	Convey("Given an KV instance", t, func() {
		kv := NewKV()

		Convey("When Open is called with an invalid path", func() {
			err := kv.Open("/root/test.dat")

			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
			})
		})

		Convey("When Close is called with invalid instance", func() {
			err := kv.Close()

			Convey("The values should be as expected", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})
}
