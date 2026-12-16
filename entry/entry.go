// Package entry provides single-line text, integer, decimal and IPv4 fields
// with optional Fyne bindings and keyboard navigation through a [Grid].
package entry

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"
)

// Field is a single logical cell, including all four octets of an [IPv4].
type Field interface {
	fyne.CanvasObject
	Validate() error
	Commit() error
	Revert()
}

type format uint8

const (
	text format = iota
	integer
	decimal
	octet
)

// Entry extends widget.Entry with input filtering and typed validation.
// Validator adds constraints to the built-in format. OnChanged receives edits
// including unfinished drafts; only complete valid values reach the binding.
type Entry struct {
	widget.Entry
	Validator fyne.StringValidator
	OnChanged func(string)

	kind           format
	value          storedValue
	updating       bool
	focused        bool
	invalid        bool
	backgroundTint color.RGBA64
	shift          bool
	grid           *Grid
	index          int
	ip             *IPv4
	part           int
}

// NewString returns a single-line Unicode field, optionally bound to data.
func NewString(data ...binding.String) *Entry { return newEntry(text, optional(data)) }

// NewInt accepts signed decimal integers in the platform int range.
func NewInt(data ...binding.Int) *Entry { return newEntry(integer, optional(data)) }

// NewFloat accepts finite decimal numbers, with either a comma or a dot.
// A bound NaN represents an absent value and is displayed as an empty field.
func NewFloat(data ...binding.Float) *Entry { return newEntry(decimal, optional(data)) }

func newEntry(kind format, data binding.DataItem) *Entry {
	e := &Entry{kind: kind}
	e.Wrapping = fyne.TextWrap(fyne.TextTruncateClip)
	e.ExtendBaseWidget(e)
	e.Entry.Validator = e.check
	e.Entry.OnChanged = func(s string) {
		e.invalid = false
		if e.updating {
			return
		}
		if e.ip != nil {
			e.ip.changed()
		} else if e.check(s) == nil {
			if err := e.value.save(e.canonical(s)); err != nil {
				e.showError(err)
			}
		}
		if e.OnChanged != nil {
			e.OnChanged(s)
		}
	}
	e.value.bind(data, e.display)
	return e
}

// allowed admits drafts that can still become valid, including a lone sign.
func (e *Entry) allowed(s string) bool {
	if e.kind == text {
		return !strings.ContainsAny(s, "\r\n\t\v\f\u0085\u2028\u2029")
	}
	if s == "" {
		return true
	}
	if e.kind == octet {
		if len(s) > 3 || len(s) > 1 && s[0] == '0' {
			return false
		}
		_, err := strconv.ParseUint(s, 10, 8)
		return err == nil
	}
	if s == "-" || s == "+" {
		return true
	}
	if e.kind == integer {
		_, err := strconv.Atoi(s)
		return err == nil
	}
	unsigned := s
	if s[0] == '-' || s[0] == '+' {
		unsigned = s[1:]
	}
	if unsigned == "." || unsigned == "," {
		return true
	}
	if strings.Trim(unsigned, "0123456789.,") != "" {
		return false
	}
	_, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	return err == nil
}

func (e *Entry) check(s string) error {
	if !e.allowed(s) {
		return errors.New("entry: invalid format")
	}
	if e.kind != text && (s == "" || s == "+" || s == "-" || strings.HasSuffix(s, ".") || strings.HasSuffix(s, ",")) {
		return errors.New("entry: incomplete number")
	}
	if e.Validator != nil {
		return e.Validator(s)
	}
	return nil
}

// canonical is only called for a complete, checked number. Keeping the
// display text separate preserves e.g. +01 and 1,50 while the user types.
func (e *Entry) canonical(s string) string {
	switch e.kind {
	case integer:
		v, _ := strconv.Atoi(s)
		return strconv.Itoa(v)
	case decimal:
		v, _ := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
		return floatText(v)
	}
	return s
}

func floatText(v float64) string {
	if math.IsNaN(v) {
		return ""
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// SetText rejects impossible input as a whole. Incomplete numeric drafts
// stay visible without overwriting the last saved value.
func (e *Entry) SetText(s string) {
	if e.allowed(s) {
		e.Entry.SetText(s)
	}
}

// Append applies the same format check as SetText.
func (e *Entry) Append(s string) {
	if e.allowed(e.Text + s) {
		e.Entry.Append(s)
	}
}

func (e *Entry) display(s string) {
	if e.Text == s {
		return
	}
	e.updating = true
	e.Entry.SetText(s)
	e.updating = false
	if e.OnChanged != nil {
		e.OnChanged(s)
	}
}

func (e *Entry) showError(err error) {
	// Fyne normally hides errors while editing. Explicit validation (Tab,
	// Enter) must show the error even if the field retains keyboard focus.
	e.invalid = err != nil
	previous := e.AlwaysShowValidationError
	e.AlwaysShowValidationError = true
	e.SetValidationError(err)
	e.AlwaysShowValidationError = previous
}

// Validate checks the current text without saving it.
func (e *Entry) Validate() error {
	err := e.check(e.Text)
	e.showError(err)
	return err
}

// Commit validates the current text and writes it to the optional binding.
func (e *Entry) Commit() error {
	if e.ip != nil {
		return e.ip.Commit()
	}
	if err := e.Validate(); err != nil {
		return err
	}
	err := e.value.save(e.canonical(e.Text))
	if err != nil {
		e.showError(err)
	}
	return err
}

// Revert discards the draft and restores the last saved value.
func (e *Entry) Revert() {
	if e.ip != nil {
		e.ip.Revert()
		return
	}
	e.showError(nil)
	e.display(e.value.saved)
}

// Unbind detaches the data source, retaining the last saved value.
func (e *Entry) Unbind() { e.value.unbind() }

func (e *Entry) prepare(v any) (func() error, error) {
	var s string
	switch n := v.(type) {
	case int:
		if e.kind != integer && e.kind != decimal {
			return nil, fmt.Errorf("unexpected int")
		}
		if e.kind == decimal {
			s = floatText(float64(n))
		} else {
			s = strconv.Itoa(n)
		}
	case float64:
		if e.kind != decimal {
			return nil, fmt.Errorf("unexpected float64")
		}
		s = floatText(n)
	case string:
		if e.kind != text {
			return nil, fmt.Errorf("unexpected string")
		}
		s = n
	default:
		return nil, fmt.Errorf("unsupported value %T", v)
	}
	if e.kind != decimal || s != "" {
		if err := e.check(s); err != nil {
			return nil, err
		}
	}
	return func() error {
		if err := e.value.save(s); err != nil {
			return err
		}
		e.display(s)
		return nil
	}, nil
}
