package test

import (
	"slices"

	"github.com/cylixlee/fwb/internal/domain"
)

// Reporter records the events and meters a use case emits.
type Reporter struct {
	Events []string
	Gauges []*Gauge
}

func (r *Reporter) Event(code string, args ...any) {
	r.Events = append(r.Events, code)
}

func (r *Reporter) StartProgress(code string, args ...any) domain.OperationProgress {
	g := &Gauge{}
	r.Gauges = append(r.Gauges, g)
	return g
}

// Has reports whether the code was emitted.
func (r *Reporter) Has(code string) bool { return slices.Contains(r.Events, code) }

// LastGauge returns the most recent meter, or nil when none was started.
func (r *Reporter) LastGauge() *Gauge {
	if len(r.Gauges) == 0 {
		return nil
	}
	return r.Gauges[len(r.Gauges)-1]
}

// Gauge records how a progress meter was finished.
type Gauge struct {
	Updates  int
	Finished bool
	Aborted  bool
}

func (g *Gauge) Update(done, total int64) { g.Updates++ }
func (g *Gauge) Done()                    { g.Finished = true }
func (g *Gauge) Abort()                   { g.Aborted = true }
