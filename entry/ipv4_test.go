package entry_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"github.com/blues-alex/fyne_ts_widgets/entry"
)

func TestIPv4ReplaceExistingAddress(t *testing.T) {
	ip := entry.NewIPv4()
	if err := ip.SetText("10.20.30.40"); err != nil {
		t.Fatal(err)
	}
	c := window(t, ip)
	c.FocusNext()
	for _, r := range "192.168.0.1" {
		// The desktop driver sends a key event before the printable rune.
		key(c.Focused(), fyne.KeyName(string(r)))
		c.Focused().TypedRune(r)
	}
	if ip.Text() != "192.168.0.1" {
		t.Fatal(ip.Text())
	}
}

func TestIPv4CommaSeparator(t *testing.T) {
	data := binding.NewString()
	_ = data.Set("10.20.30.40")
	ip := entry.NewIPv4(data)
	c := window(t, ip)
	c.FocusNext()
	for _, r := range "192,168,0,1" {
		// The decimal key may produce a comma in the active layout.
		name := fyne.KeyName(string(r))
		if r == ',' {
			name = fyne.KeyPeriod
		}
		key(c.Focused(), name)
		c.Focused().TypedRune(r)
	}
	check := func(want string) {
		t.Helper()
		if got, err := data.Get(); err != nil || got != want || ip.Text() != want {
			t.Fatalf("want %q, field %q, binding %q, err %v", want, ip.Text(), got, err)
		}
	}
	check("192.168.0.1")
	paste(c.Focused().(fyne.Shortcutable), "172,16.0,5")
	check("172.16.0.5")
	paste(c.Focused().(fyne.Shortcutable), "10,0,0,256")
	check("172.16.0.5")
}

func TestIPv4Navigation(t *testing.T) {
	data := binding.NewString()
	ip, next := entry.NewIPv4(data), entry.NewString()
	g := newGrid(t, 1, 2, ip, next)
	var events []int
	g.OnFocusChanged = func(row, col int) { events = append(events, col) }
	c := window(t, ip, next)
	if err := g.Focus(0, 0); err != nil {
		t.Fatal(err)
	}
	typeText := func(text string) {
		for _, r := range text {
			c.Focused().TypedRune(r)
		}
	}
	typeText("192.168")
	tab(c, false) // separator following automatic advance
	typeText("256")
	if s, _ := data.Get(); s != "" || ip.Validate() == nil {
		t.Fatal("premature publication", s)
	}
	tab(c, false)
	typeText("255")
	if s, _ := data.Get(); s != "192.168.25.255" || ip.Validate() != nil {
		t.Fatal(s, ip.Text())
	}
	if i, ok := g.Index(); !ok || i != 0 || len(events) != 1 {
		t.Fatal(i, events)
	}
	tab(c, true)
	typeText("0.1")
	if ip.Text() != "192.168.0.1" {
		t.Fatal(ip.Text())
	}
	tab(c, false)
	if c.Focused() != next || len(events) != 2 || events[1] != 1 {
		t.Fatal(events)
	}
	tab(c, true)
	typeText("5")
	if ip.Text() != "192.168.0.5" {
		t.Fatal(ip.Text())
	}
	_ = data.Set("127.0.0.1")
	if ip.Text() != "127.0.0.1" {
		t.Fatal(ip.Text())
	}
}

func TestIPv4PasteAndRevert(t *testing.T) {
	ip := entry.NewIPv4()
	if err := ip.SetText("10.0.0.1"); err != nil {
		t.Fatal(err)
	}
	c := window(t, ip)
	c.FocusNext()
	for _, s := range []string{"10.0.0.256", "1.2.3", "1.2.03.4", "a.b.c.d"} {
		paste(c.Focused().(fyne.Shortcutable), s)
		if ip.Text() != "10.0.0.1" || ip.SetText(s) == nil {
			t.Fatal(s, ip.Text())
		}
	}
	paste(c.Focused().(fyne.Shortcutable), "8.8.4.4")
	if ip.Text() != "8.8.4.4" {
		t.Fatal(ip.Text())
	}
	c.Focused().(fyne.Shortcutable).TypedShortcut(&fyne.ShortcutSelectAll{})
	key(c.Focused(), fyne.KeyBackspace)
	if ip.Commit() == nil {
		t.Fatal("incomplete address")
	}
	key(c.Focused(), fyne.KeyEscape)
	if ip.Text() != "8.8.4.4" {
		t.Fatal(ip.Text())
	}
}
