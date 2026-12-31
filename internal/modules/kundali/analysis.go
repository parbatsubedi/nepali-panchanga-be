package kundali

import "time"

// Calendar is what the periods of a chart need to know from the calendar.
type Calendar struct {
	Now time.Time
	// BS writes an instant's civil date; empty outside the calendar's years.
	BS func(time.Time) string
}

// Annotate writes on every dasha period its BS dates, the ages it spans and
// whether it is running.
func (k *Kundali) Annotate(c Calendar) {
	note := func(p *Period) {
		age := func(at time.Time) int { return int(float64(at.Sub(k.Birth))/year + 1e-6) }
		p.StartBS, p.EndBS = c.BS(p.Start.In(k.Birth.Location())), c.BS(p.End.In(k.Birth.Location()))
		p.StartAge, p.EndAge = age(p.Start), age(p.End)
		p.Current = !c.Now.Before(p.Start) && c.Now.Before(p.End)
	}
	for _, dashas := range [][]Dasha{k.Dashas, k.DashasUncut} {
		for i := range dashas {
			note(&dashas[i].Period)
			for j := range dashas[i].Antar {
				note(&dashas[i].Antar[j])
			}
		}
	}
	for _, periods := range [][]Period{k.Tribhagi, k.TribhagiUncut, k.Yogini, k.YoginiUncut} {
		for i := range periods {
			note(&periods[i])
		}
	}
}
