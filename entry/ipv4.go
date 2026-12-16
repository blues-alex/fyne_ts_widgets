package entry

import (
	"errors"
	"image/color"
	"net/netip"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"
)

// IPv4 edits four octets as a single [Field] and binding.String value.
type IPv4 struct {
	widget.DisableableWidget
	parts [4]*Entry
	value storedValue
	auto  bool // consume one separator immediately after a three-digit octet
}

// NewIPv4 creates an IPv4 field, optionally bound to a dotted decimal address.
func NewIPv4(data ...binding.String) *IPv4 {
	ip := &IPv4{}
	ip.ExtendBaseWidget(ip)
	for i := range ip.parts {
		e := newEntry(octet, nil)
		e.ip = ip
		e.part = i
		ip.parts[i] = e
	}
	ip.value.bind(optional(data), ip.display)
	return ip
}

// CreateRenderer lays out the four editors with dot separators.
func (ip *IPv4) CreateRenderer() fyne.WidgetRenderer {
	row := container.NewGridWithColumns(4)
	for i, e := range ip.parts {
		if i == 3 {
			row.Add(e)
		} else {
			row.Add(container.NewBorder(nil, nil, nil, widget.NewLabel("."), e))
		}
	}
	return widget.NewSimpleRenderer(row)
}

func (ip *IPv4) editors() []*Entry { return ip.parts[:] }

// SetBackgroundTint applies the same input background tint to every octet.
func (ip *IPv4) SetBackgroundTint(tint color.Color) {
	for _, part := range ip.parts {
		part.SetBackgroundTint(tint)
	}
}

// Disable disables every octet.
func (ip *IPv4) Disable() {
	ip.DisableableWidget.Disable()
	for _, p := range ip.parts {
		p.Disable()
	}
}

// Enable enables every octet.
func (ip *IPv4) Enable() {
	ip.DisableableWidget.Enable()
	for _, p := range ip.parts {
		p.Enable()
	}
}

// Text joins the current octets, including any incomplete ones.
func (ip *IPv4) Text() string {
	return ip.parts[0].Text + "." + ip.parts[1].Text + "." + ip.parts[2].Text + "." + ip.parts[3].Text
}

func address(s string) error {
	a, err := netip.ParseAddr(s)
	if err != nil || !a.Is4() {
		return errors.New("entry: invalid IPv4 address")
	}
	return nil
}

// SetText replaces the entire address only if all four octets are valid.
func (ip *IPv4) SetText(s string) error {
	if err := address(s); err != nil {
		return err
	}
	if err := ip.value.save(s); err != nil {
		return err
	}
	ip.display(s)
	return nil
}

func (ip *IPv4) display(s string) {
	ip.auto = false
	var parts [4]string
	if address(s) == nil {
		copy(parts[:], strings.Split(s, "."))
	}
	for i, p := range ip.parts {
		p.display(parts[i])
	}
}

func (ip *IPv4) changed() {
	ip.auto = false
	s := ip.Text()
	if address(s) == nil {
		if err := ip.value.save(s); err != nil {
			ip.parts[3].showError(err)
		}
	}
}

// Validate reports incomplete or invalid octets without saving.
func (ip *IPv4) Validate() error {
	for _, p := range ip.parts {
		if err := p.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// Commit writes only a complete address to the optional binding.
func (ip *IPv4) Commit() error {
	if err := ip.Validate(); err != nil {
		return err
	}
	return ip.value.save(ip.Text())
}

// Revert restores all four octets together.
func (ip *IPv4) Revert() { ip.display(ip.value.saved) }

// Unbind disconnects the optional binding, retaining the last saved address.
func (ip *IPv4) Unbind() { ip.value.unbind() }

func (ip *IPv4) prepare(v any) (func() error, error) {
	s, ok := v.(string)
	if !ok {
		return nil, errors.New("expected IPv4 string")
	}
	if err := address(s); err != nil {
		return nil, err
	}
	return func() error { return ip.SetText(s) }, nil
}

func (ip *IPv4) advance(e *Entry, back, separator bool) {
	if back {
		if e.part > 0 {
			ip.parts[e.part-1].focus()
		} else {
			e.leave(true)
		}
		return
	}
	if ip.auto {
		ip.auto = false
		return
	}
	if e.Validate() != nil {
		return
	}
	if e.part < 3 {
		ip.parts[e.part+1].focus()
		return
	}
	if !separator && ip.Commit() == nil {
		e.leave(false)
	}
}
