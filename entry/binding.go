package entry

import (
	"math"
	"strconv"

	"fyne.io/fyne/v2/data/binding"
)

func optional[T binding.DataItem](items []T) binding.DataItem {
	switch len(items) {
	case 0:
		return nil
	case 1:
		return items[0]
	default:
		panic("entry: expected at most one binding")
	}
}

// storedValue remembers the last complete value independently of the draft.
// Fyne can deliver notifications synchronously or later on the UI thread.
type storedValue struct {
	saved    string
	data     binding.DataItem
	listener binding.DataListener
	writing  bool
}

func (v *storedValue) bind(data binding.DataItem, display func(string)) {
	if data == nil {
		return
	}
	v.data = data
	update := func() {
		if v.writing || v.data == nil {
			return
		}
		var s string
		var err error
		switch d := data.(type) {
		case binding.String:
			s, err = d.Get()
		case binding.Int:
			var n int
			n, err = d.Get()
			s = strconv.Itoa(n)
		case binding.Float:
			var f float64
			f, err = d.Get()
			s = floatText(f)
		}
		if err == nil && v.saved != s {
			v.saved = s
			display(s)
		}
	}
	update()
	v.listener = binding.NewDataListener(update)
	data.AddListener(v.listener)
}

func (v *storedValue) unbind() {
	if v.data != nil {
		v.data.RemoveListener(v.listener)
		v.data = nil
		v.listener = nil
	}
}

func (v *storedValue) save(s string) error {
	// A queued notification can leave saved behind the current binding value.
	// Let the binding itself decide whether a write is redundant.
	if v.data == nil && s == v.saved {
		return nil
	}
	v.writing = true
	defer func() { v.writing = false }()
	var err error
	switch d := v.data.(type) {
	case binding.String:
		err = d.Set(s)
	case binding.Int:
		n, _ := strconv.Atoi(s)
		err = d.Set(n)
	case binding.Float:
		f := math.NaN()
		if s != "" {
			f, _ = strconv.ParseFloat(s, 64)
		}
		err = d.Set(f)
	}
	if err == nil {
		v.saved = s
	}
	return err
}
