// Package plot draws live measurements in Fyne widgets and PNG images.
//
// Use [New] with one or more [Series]. Bind each coordinate to a list or
// combine individual numeric bindings with [Cells]. Data notifications are
// coalesced into at most 30 redraw requests per second. No manual refresh is
// needed. Update individual binding.Float values from any goroutine; use
// fyne.Do for list mutations and widget calls from background goroutines.
package plot
