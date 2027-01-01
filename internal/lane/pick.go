package lane

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// Pick returns the strictest lane that any changed file asks for, and why.
// It follows the rules in before, so a change can't loosen the rules it's judged by.
func Pick(files []string, asked []Reason, before, after Version) (Lane, []Reason) {
	reasons := slices.Clone(asked)
	touched := map[string]bool{}
	for _, file := range files {
		r := judge(file, before, after)
		reasons = append(reasons, r)
		if r.Lane == Quick {
			touched[users(file, before, after)[0]] = true
		}
	}
	if len(touched) > 1 { // each file is small, but together they aren't
		names := slices.Sorted(maps.Keys(touched))
		reasons = append(reasons, Reason{Standard, "", "changes several features: " + strings.Join(names, ", ")})
	}
	slices.SortStableFunc(reasons, func(a, b Reason) int { return cmp.Compare(b.Lane, a.Lane) })
	if len(reasons) == 0 {
		return NoShip, nil
	}
	return reasons[0].Lane, reasons
}

func judge(file string, before, after Version) Reason {
	rules := before.Config.Lanes
	names := users(file, before, after)
	_, was := before.Pages[file]
	_, is := after.Pages[file]

	switch {
	case file == "theseus.yaml" && onlyAdds(before, after):
		return Reason{Standard, file, "only adds a feature"}
	case file == "theseus.yaml":
		return Reason{Careful, file, "changes the rules"}
	case listed(rules.Careful, file):
		return Reason{Careful, file, "listed as careful"}
	case slices.ContainsFunc(names, func(n string) bool {
		return before.Config.Features[n].Shared || after.Config.Features[n].Shared
	}):
		return Reason{Careful, file, "used by a shared feature"}
	case !was && is:
		return Reason{Standard, file, "adds " + after.Pages[file]}
	case was && !is:
		return Reason{Standard, file, "removes " + before.Pages[file]}
	case len(names) == 1:
		return Reason{Quick, file, "only " + names[0]}
	case len(names) > 1:
		return Reason{Standard, file, "used by " + strings.Join(names, ", ")}
	case listed(rules.NoShip, file): // after the features, so code they use always counts
		return Reason{NoShip, file, "doesn't run"}
	}
	return Reason{Standard, file, "in no feature, so it could affect all of them"}
}
