// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"log"
	"time"

	"github.com/infrashift/miso-template/template"
)

// This type is the "wait" timer of one template. The timer starts at the first
// change. Each change in the next "min" time starts the timer again, until the
// "max" time is over.
type quiescence struct {
	template *template.Template
	min      time.Duration
	max      time.Duration
	ch       chan<- *template.Template
	stopCh   <-chan struct{}
	timer    *time.Timer
	deadline time.Time
}

// newQuiescence makes a timer for a template. The first call of tick starts it.
func newQuiescence(ch chan<- *template.Template, stopCh <-chan struct{}, shortest, longest time.Duration, t *template.Template) *quiescence {
	return &quiescence{template: t, min: shortest, max: longest, ch: ch, stopCh: stopCh}
}

// startQuiescence makes a timer for each template that has a "wait" block and no
// timer. The block of the template has priority over the global block.
func (r *Runner) startQuiescence() {
	for _, t := range r.templates {
		if _, ok := r.quiescenceMap[t.ID()]; ok {
			continue
		}
		wait := t.Config().Wait
		if !*wait.Enabled {
			wait = r.config.Wait
		}
		if *wait.Enabled {
			log.Printf("[DEBUG] (runner) enabling quiescence for %q", t.ID())
			r.quiescenceMap[t.ID()] = newQuiescence(r.quiescenceCh, r.DoneCh, *wait.Min, *wait.Max, t)
		}
	}
}

// tick starts the timer, or starts it again if it runs.
func (q *quiescence) tick() {
	now := time.Now()
	if q.timer == nil {
		q.timer = time.NewTimer(q.min)
		q.deadline = now.Add(q.max)
		go q.send(q.timer.C)
		return
	}

	// After the end of the timer, a new start has no effect, because send reads the
	// timer only one time. The runner then makes a new timer for the template.
	if now.Add(q.min).Before(q.deadline) {
		q.timer.Reset(q.min)
	} else if rest := q.deadline.Sub(now); rest > 0 {
		q.timer.Reset(rest)
	}
}

// send waits for the end of the timer. Then it gives the template to the runner. It
// stops when the runner stops.
func (q *quiescence) send(timerCh <-chan time.Time) {
	select {
	case <-timerCh:
	case <-q.stopCh:
		return
	}
	select {
	case q.ch <- q.template:
	case <-q.stopCh:
	}
}
