package plot

import (
	"errors"
	"image"
	"slices"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/data/binding"
)

type cells []binding.Float

// Cells binds one coordinate per cell, without copying their values.
func Cells(values ...binding.Float) Source { return cells(slices.Clone(values)) }

func (c cells) Get() ([]float64, error) {
	v := make([]float64, len(c))
	for i, item := range c {
		if item == nil {
			return nil, errors.New("plot: nil cell")
		}
		x, err := item.Get()
		if err != nil {
			return nil, err
		}
		v[i] = x
	}
	return v, nil
}

func (c cells) AddListener(l binding.DataListener) {
	for _, item := range c {
		if item != nil {
			item.AddListener(l)
		}
	}
}

func (c cells) RemoveListener(l binding.DataListener) {
	for _, item := range c {
		if item != nil {
			item.RemoveListener(l)
		}
	}
}

// FloatList notifies the list on size changes, but individual items on edits.
// Reconcile subscriptions once per frame, never inside a binding callback.
type subscription struct {
	source            Source
	listener          binding.DataListener
	items             []binding.DataItem
	structureChanged  atomic.Bool
	structureListener binding.DataListener
}

func (s *subscription) syncItems() {
	if !s.structureChanged.Swap(false) {
		return
	}
	list := s.source.(binding.FloatList)
	n := list.Length()
	for i := 0; i < n; i++ {
		item, err := list.GetItem(i)
		if err != nil {
			break
		}
		if i < len(s.items) {
			if item == s.items[i] {
				continue
			}
			s.items[i].RemoveListener(s.listener)
			s.items[i] = item
		} else {
			s.items = append(s.items, item)
		}
		item.AddListener(s.listener)
	}
	if n < len(s.items) {
		for _, item := range s.items[n:] {
			item.RemoveListener(s.listener)
		}
		s.items = slices.Delete(s.items, n, len(s.items))
	}
}

func (s *subscription) close() {
	s.source.RemoveListener(s.structureListener)
	for _, item := range s.items {
		item.RemoveListener(s.listener)
	}
}

type renderer struct {
	p                  *Plot
	raster             *canvas.Raster
	subs               []*subscription
	pending, destroyed atomic.Bool
}

// CreateRenderer implements fyne.Widget. Fyne manages the renderer's lifetime.
func (p *Plot) CreateRenderer() fyne.WidgetRenderer {
	r := &renderer{p: p}
	r.raster = canvas.NewRaster(func(w, h int) image.Image {
		for _, sub := range r.subs {
			sub.syncItems()
		}
		scale := 1.0
		if size := r.raster.Size(); size.Width > 0 {
			scale = float64(w) / float64(size.Width)
		}
		im, _ := p.render(max(1, w), max(1, h), max(.1, scale))
		return im
	})
	p.renderer = r
	r.bind()
	return r
}

func (r *renderer) bind() {
	for _, sub := range r.subs {
		sub.close()
	}
	r.subs = nil
	for _, series := range r.p.series {
		for _, src := range []Source{series.X, series.Y} {
			if src == nil {
				continue
			}
			l := binding.NewDataListener(r.invalidate)
			s := &subscription{source: src, listener: l, structureListener: l}
			if _, ok := src.(binding.FloatList); ok {
				s.structureListener = binding.NewDataListener(func() {
					s.structureChanged.Store(true)
					r.invalidate()
				})
				s.structureChanged.Store(true)
			}
			r.subs = append(r.subs, s)
			src.AddListener(s.structureListener)
			s.syncItems()
		}
	}
}

func (r *renderer) invalidate() {
	if r.destroyed.Load() || !r.pending.CompareAndSwap(false, true) {
		return
	}
	time.AfterFunc(time.Second/30, func() {
		if r.destroyed.Load() {
			return
		}
		fyne.Do(func() {
			r.pending.Store(false)
			if !r.destroyed.Load() {
				r.Refresh()
			}
		})
	})
}

func (r *renderer) Layout(size fyne.Size)        { r.raster.Resize(size) }
func (r *renderer) MinSize() fyne.Size           { return fyne.NewSize(220, 150) }
func (r *renderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.raster} }
func (r *renderer) Refresh()                     { r.raster.Refresh() }
func (r *renderer) Destroy() {
	if r.destroyed.Swap(true) {
		return
	}
	for _, sub := range r.subs {
		sub.close()
	}
	r.subs = nil
	if r.p.renderer == r {
		r.p.renderer = nil
	}
}
