package github

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yengner/theseus/internal/api"
)

// The replies have the same shape as GitHub's, with only the fields we read.
const fakeGitHub = `
echo "$2" >> asked
case "$2" in
*pulls*) cat <<'END'
[{"number":18,"title":"Rename a column","state":"open","html_url":"https://github.com/x/18","merge_commit_sha":"trial","merged_at":null,
  "updated_at":"2027-01-01T20:00:00Z","user":{"login":"Yengner"},"head":{"ref":"rename","sha":"aaa"}},
 {"number":17,"title":"Fix a typo","state":"closed","html_url":"https://github.com/x/17","merge_commit_sha":"ccc","merged_at":"2027-01-01T19:00:00Z",
  "updated_at":"2027-01-01T19:00:00Z","user":{"login":"Yengner"},"head":{"ref":"typo","sha":"bbb"}}]
END
;;
*event=pull_request*) cat <<'END'
{"workflow_runs":[
 {"id":3,"run_attempt":1,"workflow_id":9,"head_sha":"aaa","status":"in_progress"},
 {"id":2,"run_attempt":1,"workflow_id":9,"head_sha":"aaa","status":"completed"},
 {"id":1,"run_attempt":1,"workflow_id":9,"head_sha":"bbb","status":"completed"}]}
END
;;
*runs/3/jobs*) cat <<'END'
{"jobs":[
 {"id":31,"name":"lane","status":"completed","conclusion":"success","started_at":"2027-01-01T20:00:00Z","completed_at":"2027-01-01T20:00:30Z","steps":[
  {"name":"Set up job","status":"completed","conclusion":"success"},{"name":"Pick","status":"completed","conclusion":"success"},{"name":"Post Run x","status":"completed","conclusion":"success"}]},
 {"id":32,"name":"uat","status":"in_progress","conclusion":null,"started_at":"2027-01-01T20:00:31Z","completed_at":null,"steps":[
  {"name":"Does this version work?","status":"completed","conclusion":"success"},{"name":"Can we still go back to the last one?","status":"completed","conclusion":"failure"},{"name":"Can it take a crowd?","status":"queued","conclusion":null}]}]}
END
;;
*runs/1/jobs*) echo '{"jobs":[{"id":11,"name":"check","status":"completed","conclusion":"success","steps":[{"name":"Set up job","status":"completed","conclusion":"failure"}]},{"id":12,"name":"uat","status":"completed","conclusion":"skipped","steps":[]}]}' ;;
*check-runs/31/annotations*) printf '%s' '[{"title":"","message":"something else"},{"title":"Lane","message":"careful\ncareful   listed as careful  worker/schema.sql\n"}]' ;;
*) echo "unexpected: $2" >&2; exit 1 ;;
esac`

func TestChanges(t *testing.T) {
	dir := fakeGH(t, fakeGitHub)
	w := NewWatcher(dir)
	list, err := w.Changes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("got %d changes, want 2", len(list))
	}

	open := list[0]
	if !open.Open || open.Merged != "" { // GitHub fills in merge_commit_sha before anyone merges
		t.Errorf("open = %v, merged = %q, want an open change that isn't merged", open.Open, open.Merged)
	}
	if open.Lane != "careful" || len(open.Why) != 1 || !strings.Contains(open.Why[0], "schema.sql") {
		t.Errorf("lane = %q, why = %q", open.Lane, open.Why)
	}
	if len(open.Jobs) != 2 { // the older run of the same workflow doesn't count
		t.Fatalf("jobs = %+v, want lane and uat", open.Jobs)
	}
	if lane := open.Jobs[0]; lane.Stage != api.StageDev || len(lane.Steps) != 1 || lane.Steps[0].Name != "Pick" {
		t.Errorf("lane = %+v, want one step without GitHub's housekeeping", lane)
	}
	uat := open.Jobs[1]
	if uat.Stage != api.StageUAT || uat.Status != api.RunRunning || !uat.Finished.IsZero() {
		t.Errorf("uat = %+v, want it running", uat)
	}
	for i, want := range []string{api.RunPassed, api.RunFailed, api.JobWaiting} {
		if got := uat.Steps[i].Status; got != want {
			t.Errorf("%s: got %s, want %s", uat.Steps[i].Name, got, want)
		}
	}

	merged := list[1]
	if merged.Open || merged.Merged != "ccc" || merged.MergedAt.Hour() != 19 || merged.Jobs[1].Status != api.JobSkipped {
		t.Errorf("merged = %+v", merged)
	}
	if len(merged.Jobs[0].Steps) != 1 {
		t.Error("a housekeeping step that failed has to show, or nobody knows why it's red")
	}

	// A finished run never changes, so only the busy one is asked about again.
	if _, err := w.Changes(context.Background()); err != nil {
		t.Fatal(err)
	}
	asked, err := os.ReadFile(filepath.Join(dir, "asked"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(asked), "runs/1/jobs"); n != 1 {
		t.Errorf("asked about a finished run %d times, want once", n)
	}
	if n := strings.Count(string(asked), "runs/3/jobs"); n != 2 {
		t.Errorf("asked about the busy run %d times, want 2", n)
	}
}
