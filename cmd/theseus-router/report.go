package main

import (
	"context"
	"log"
	"maps"
	"slices"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/routes"
)

// newReport describes what the router sees right now.
func newReport(features routes.Map, visits, oldVisits *tracker, pins *pinList, rescues *rescuer, newApp, oldApp *version) api.RouterReport {
	r := api.RouterReport{NewUp: newApp.up.Load(), OldUp: oldApp.up.Load()}
	for _, name := range slices.Sorted(maps.Keys(features)) {
		own := visits.total(name)
		trouble := ""
		if pins.has(name) || (!r.NewUp && r.OldUp) {
			own = oldVisits.total(name)
			if bad, why := judge(own, normal); bad {
				trouble = why + " on old, and there's nowhere else to send people"
			}
		} else if bad, why := judge(own, normal); bad && features[name].Shared {
			trouble = why + ". It's shared, so Theseus won't switch it"
		} else {
			trouble = rescues.stuck(name)
		}
		r.Features = append(r.Features, api.FeatureReport{
			Name:      name,
			Shared:    features[name].Shared,
			Visits:    own.visits,
			Errors:    own.errors,
			Trouble:   trouble,
			Switching: rescues.switching(name),
		})
	}
	return r
}

// sendReports tells the hub what the router sees, starting right away.
func sendReports(ctx context.Context, hub *api.Client, service string, report func() api.RouterReport) {
	for {
		if err := hub.SendRouterReport(ctx, service, report()); err != nil {
			log.Println("couldn't send a report:", err)
		}
		time.Sleep(2 * time.Second)
	}
}
