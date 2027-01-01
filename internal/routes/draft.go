package routes

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/Yengner/theseus/internal/fingerprint"
)

// Draft groups an app's addresses into features. It starts with the first word
// of each address, then joins groups that clearly belong together.
func Draft(app string, src fingerprint.Source, tsconfig string) (*fingerprint.Config, error) {
	cfg := &fingerprint.Config{
		App:      app,
		Aliases:  map[string]string{},
		Features: map[string]fingerprint.Feature{},
	}
	for _, m := range aliasRE.FindAllStringSubmatch(tsconfig, -1) {
		cfg.Aliases[m[1]] = m[2]
	}
	pages := Find(src.Blobs())
	if !slices.ContainsFunc(pages, func(r Route) bool { return r.Address == "/login" }) {
		cfg.Health = "/" // no login page, so check the home page
	}
	for _, r := range pages {
		name, entry := group(r)
		if known := knownNames[name]; known != "" {
			name = known
		}
		if folder := websiteRE.FindString(r.File); folder != "" {
			name, entry = "website", folder
		}
		f := cfg.Features[name]
		if !slices.Contains(f.Entry, entry) {
			f.Entry = append(f.Entry, entry)
		}
		cfg.Features[name] = f
	}

	// "integration" and "integrations" are the same thing.
	for _, name := range slices.Sorted(maps.Keys(cfg.Features)) {
		if _, ok := cfg.Features[name+"s"]; ok {
			Merge(cfg, name+"s", name)
		}
	}
	if err := joinPrivateAPIs(cfg, src); err != nil {
		return nil, err
	}
	// What's left with no pages is used by several features, and login by all of them.
	for name, f := range cfg.Features {
		f.Shared = name == "auth" || onlyAPI(f)
		cfg.Features[name] = f
	}
	return cfg, nil
}

// websiteRE finds the folder that holds an app's public website.
var websiteRE = regexp.MustCompile(`^.*/\((public|marketing|website|site|landing)\)/`)

// knownNames are pages almost every app has under different names.
var knownNames = map[string]string{
	"privacy": "legal", "privacy-policy": "legal", "terms": "legal",
	"terms-of-service": "legal", "data-deletion": "legal", "cookies": "legal",
	"login": "auth", "sign-in": "auth", "signin": "auth", "logout": "auth",
	"signup": "auth", "sign-up": "auth", "register": "auth",
	"forgot-password": "auth", "reset-password": "auth",
}

// joinPrivateAPIs moves an API into a feature when nobody else calls it.
func joinPrivateAPIs(cfg *fingerprint.Config, src fingerprint.Source) error {
	// Layouts wrap many pages, so an API they call belongs to nobody.
	const layouts = "(layouts)"
	all := &fingerprint.Config{Aliases: cfg.Aliases, Features: maps.Clone(cfg.Features)}
	var frames []string
	for file := range src.Blobs() {
		if strings.HasPrefix(path.Base(file), "layout.") {
			frames = append(frames, file)
		}
	}
	all.Features[layouts] = fingerprint.Feature{Entry: frames}

	calls := map[string][]string{} // API -> features that call it
	seen := map[string][]string{}  // file -> APIs it calls
	scanner := fingerprint.NewScanner(all, src)
	for _, name := range slices.Sorted(maps.Keys(all.Features)) {
		print, err := scanner.Feature(name)
		if err != nil {
			return err
		}
		for file := range print.Files {
			apis, ok := seen[file]
			if !ok {
				code, err := src.Read(file)
				if err != nil {
					return err
				}
				for _, m := range apiRE.FindAllSubmatch(code, -1) {
					apis = append(apis, string(m[1]))
				}
				seen[file] = apis
			}
			for _, api := range apis {
				if api != name && !slices.Contains(calls[api], name) {
					calls[api] = append(calls[api], name)
				}
			}
		}
	}

	for _, api := range slices.Sorted(maps.Keys(calls)) {
		users := calls[api]
		if len(users) == 1 && users[0] != layouts && onlyAPI(cfg.Features[api]) {
			Merge(cfg, users[0], api)
		}
	}
	return nil
}

// onlyAPI reports whether a feature has no pages of its own.
func onlyAPI(f fingerprint.Feature) bool {
	return len(f.Entry) > 0 && !slices.ContainsFunc(f.Entry, func(e string) bool {
		return !strings.Contains(e, "app/api/")
	})
}

// apiRE finds the name in "/api/name".
var apiRE = regexp.MustCompile("[\"'`}]/api/([A-Za-z0-9_-]+)")

// Merge moves every entry in from into the feature called into.
// Merging into a new name is also how you rename.
func Merge(cfg *fingerprint.Config, into string, from ...string) error {
	for _, name := range from {
		if _, ok := cfg.Features[name]; !ok {
			return fmt.Errorf("there's no feature called %s", name)
		}
	}
	for _, name := range from {
		if name == into {
			continue
		}
		f, exists := cfg.Features[into]
		if !exists {
			f.Shared = cfg.Features[name].Shared // a rename keeps it
		}
		f.Entry = append(slices.Clone(f.Entry), cfg.Features[name].Entry...)
		f.Try = append(slices.Clone(f.Try), cfg.Features[name].Try...)
		cfg.Features[into] = f
		delete(cfg.Features, name)
	}
	return nil
}

func writeSettings(b *strings.Builder, note, name string, s fingerprint.Settings) {
	if len(s.Args) == 0 {
		return
	}
	fmt.Fprintf(b, "\n# %s\n%s:\n  env_file: %q\n  args:\n", note, name, s.EnvFile)
	for _, arg := range s.Args {
		fmt.Fprintf(b, "    - %s\n", arg)
	}
}

func writeList(b *strings.Builder, name string, list []string) {
	if len(list) == 0 {
		return
	}
	fmt.Fprintf(b, "  %s:\n", name)
	for _, entry := range list {
		fmt.Fprintf(b, "    - %q\n", entry)
	}
}

// Write turns a feature list into the text of theseus.yaml.
func Write(cfg *fingerprint.Config) string {
	var b strings.Builder

	fmt.Fprintf(&b, "app: %s\n", cfg.App)
	if cfg.Health != "" {
		fmt.Fprintf(&b, "health: %q # answers 200 when the app works\n", cfg.Health)
	}
	writeSettings(&b, "These end up inside the image, so never list a secret.", "build", cfg.Build)
	writeSettings(&b, "The app gets these when it starts.", "run", cfg.Run)

	if cfg.Ship.Check != "" {
		fmt.Fprintf(&b, "\n# Only ship commits that are on this branch and passed this check.\nship:\n  branch: %q\n  check: %q\n", cfg.Ship.Branch, cfg.Ship.Check)
	}

	if len(cfg.Lanes.NoShip)+len(cfg.Lanes.Careful) > 0 {
		b.WriteString("\n# How much testing a file needs. Everything else depends on which features use it.\nlanes:\n")
		writeList(&b, "no_ship", cfg.Lanes.NoShip)
		writeList(&b, "careful", cfg.Lanes.Careful)
	}

	b.WriteString("\n# How imports map to folders.\naliases:\n")
	for _, prefix := range slices.Sorted(maps.Keys(cfg.Aliases)) {
		fmt.Fprintf(&b, "  %q: %q\n", prefix, cfg.Aliases[prefix])
	}

	b.WriteString("\n# Each feature can be rolled back by itself.\n# To join or rename them: theseus merge <into> <from>...\nfeatures:\n")
	for _, name := range slices.Sorted(maps.Keys(cfg.Features)) {
		fmt.Fprintf(&b, "  %s:\n", name)
		if cfg.Features[name].Shared {
			b.WriteString("    shared: true # only a person can switch it\n")
		}
		b.WriteString("    entry:\n")
		for _, entry := range slices.Sorted(slices.Values(cfg.Features[name].Entry)) {
			fmt.Fprintf(&b, "      - %q\n", entry)
		}
		if len(cfg.Features[name].Try) > 0 {
			b.WriteString("    try: # visited before each release\n")
			for _, address := range cfg.Features[name].Try {
				fmt.Fprintf(&b, "      - %q\n", address)
			}
		}

	}
	return b.String()
}

// aliasRE finds lines like "@/*": ["./src/*"] in tsconfig.json.
var aliasRE = regexp.MustCompile(`"([^"*]+)\*"\s*:\s*\[\s*"(?:\./)?([^"*]*)\*"`)

// group returns a route's feature name and the folder or file to list for it.
func group(r Route) (name, entry string) {
	parts := strings.Split(strings.Trim(r.Address, "/"), "/")
	if parts[0] == "api" && len(parts) > 1 {
		parts = parts[1:]
	}
	name = parts[0]
	if name == "" {
		return "home", r.File
	}
	if strings.HasPrefix(name, "[") {
		return "other", r.File
	}
	before, _, _ := strings.Cut(r.File, "/"+name+"/")
	return name, before + "/" + name + "/"
}
