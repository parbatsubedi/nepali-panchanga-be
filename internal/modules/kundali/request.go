package kundali

import "time"

// Request is what was typed to ask for a chart. It is kept; the chart is
// calculated again whenever it is wanted.
type Request struct {
	FullName, FatherName, BirthPlace string
	BirthDate                        time.Time // AD civil date
	BirthTime                        string    // HH:MM at the place
	Latitude, Longitude              float64
	Timezone                         string
}
