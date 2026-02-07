package save

import (
	"fmt"
	"io/fs"
	"syscall/js"
)

// DefaultPath is a key in the browser's local storage.
func DefaultPath() string { return "battle-city/save.json" }

// storage runs f with local storage. Browsers throw when it is full or
// forbidden, that must not take the game down.
func storage(f func(s js.Value)) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("local storage: %v", r)
		}
	}()
	f(js.Global().Get("localStorage"))
	return nil
}

func read(path string) (b []byte, err error) {
	err = storage(func(s js.Value) {
		if v := s.Call("getItem", path); v.Type() == js.TypeString {
			b = []byte(v.String())
		}
	})
	if err == nil && b == nil {
		err = fs.ErrNotExist
	}
	return b, err
}

func putAside(path string) error {
	return storage(func(s js.Value) {
		s.Call("setItem", path+".broken", s.Call("getItem", path))
		s.Call("removeItem", path)
	})
}

func write(path string, b []byte) error {
	return storage(func(s js.Value) { s.Call("setItem", path, string(b)) })
}

// Export offers a file for download.
func Export(name string, b []byte) (string, error) {
	doc := js.Global().Get("document")
	a := doc.Call("createElement", "a")
	a.Set("href", "data:application/json;charset=utf-8,"+js.Global().Call("encodeURIComponent", string(b)).String())
	a.Set("download", name)
	a.Call("click")
	return "DOWNLOADED", nil
}
