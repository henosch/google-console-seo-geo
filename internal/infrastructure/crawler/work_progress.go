package crawler

import "sync/atomic"

// WorkProgress counts units of work (mostly network requests) during the
// site-level analysis so the UI can show progress and a remaining-time estimate.
// All methods are safe on a nil receiver, so checkers can call them unconditionally.
type WorkProgress struct {
	done  atomic.Int64
	total atomic.Int64
}

func NewWorkProgress() *WorkProgress {
	return &WorkProgress{}
}

func (p *WorkProgress) SetTotal(total int) {
	if p == nil {
		return
	}
	p.total.Store(int64(total))
}

// Done marks units as finished; done never exceeds total.
func (p *WorkProgress) Done(units int) {
	if p == nil || units <= 0 {
		return
	}
	newDone := p.done.Add(int64(units))
	if total := p.total.Load(); total > 0 && newDone > total {
		p.done.Store(total)
	}
}

// AtLeast raises done to the given value (used to resync after a step whose
// estimate was higher than the work it actually did).
func (p *WorkProgress) AtLeast(units int) {
	if p == nil {
		return
	}
	target := int64(units)
	if total := p.total.Load(); total > 0 && target > total {
		target = total
	}
	for {
		current := p.done.Load()
		if current >= target || p.done.CompareAndSwap(current, target) {
			return
		}
	}
}

func (p *WorkProgress) Snapshot() (done int, total int) {
	if p == nil {
		return 0, 0
	}
	return int(p.done.Load()), int(p.total.Load())
}
