package api

import "time"

// Count is how many visits there were, and how many of them failed.
type Count struct {
	Visits int `json:"visits"`
	Errors int `json:"errors"`
}

// Minute is everyone who visited during one minute, whichever copy answered.
type Minute struct {
	At       time.Time        `json:"at"`     // when the minute started
	New      Count            `json:"new"`    // by copy
	Old      Count            `json:"old"`    //
	Canary   Count            `json:"canary"` //
	Nobody   Count            `json:"nobody"` // no copy was up, so all of these failed
	Features map[string]Count `json:"features"`
}
