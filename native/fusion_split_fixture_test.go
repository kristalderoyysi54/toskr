package main

import "slices"

// fuseSplitAt：两扇并排的测试夹具——左边占 ratio，oldestRight 时右边那扇先加入。
func fuseSplitAt(l, r *fuseSlot, ratio float64, oldestRight bool) *fuseSplit {
	p := &fuseSplit{slots: []*fuseSlot{l, r}, shares: []float64{ratio, 1 - ratio}, joined: []*fuseSlot{l, r}}
	if oldestRight {
		p.joined = []*fuseSlot{r, l}
	}
	return p
}

// ratio：两扇并排时左边那扇的比例。
func (p *fuseSplit) ratio() float64 { return p.shares[0] }

// oldestRight：两扇并排时右边那扇先加入。
func (p *fuseSplit) oldestRight() bool { return p.oldest() == p.slots[len(p.slots)-1] }

// fuseSameSplit：两份并排的布局（各扇、位置、比例、加入先后）相同。
func fuseSameSplit(a, b fuseSplit) bool {
	return slices.Equal(a.slots, b.slots) && slices.Equal(a.frames, b.frames) && slices.Equal(a.shares, b.shares) && slices.Equal(a.joined, b.joined)
}

// swap：拖着的那扇此刻对着别的位置（松手就换位）。
func (p *fuseSplit) swap() bool { return p.live && p.dragged != nil && p.to != p.index(p.dragged) }
