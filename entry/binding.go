package entry

import (
	"fmt"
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

func readBinding(data binding.DataItem) (string, error) {
	switch d := data.(type) {
	case binding.String:
		return d.Get()
	case binding.Int:
		n, err := d.Get()
		return strconv.Itoa(n), err
	case binding.Float:
		f, err := d.Get()
		return floatText(f), err
	}
	return "", fmt.Errorf("entry: unsupported binding %T", data)
}

func (v *storedValue) bind(data binding.DataItem, display func(string)) {
	if data == nil {
		return
	}
	if s, err := readBinding(data); err == nil {
		v.saved = s
		display(s)
	}
	v.subscribe(data, display)
}

func (v *storedValue) subscribe(data binding.DataItem, display func(string)) {
	v.data = data
	// A notification queued before RemoveListener may arrive after a swap,
	// even after selecting the original source again.
	var listener binding.DataListener
	listener = binding.NewDataListener(func() {
		if v.writing || v.listener != listener {
			return
		}
		s, err := readBinding(data)
		if err == nil && v.saved != s {
			v.saved = s
			display(s)
		}
	})
	v.listener = listener
	data.AddListener(listener)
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
