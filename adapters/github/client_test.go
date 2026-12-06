package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			recorder := httptest.NewRecorder()
			handler(recorder, r)
			return recorder.Result(), nil
		}),
	}
	client, err := NewClient(Config{
		Token:      "test-token",
		APIURL:     "https://api.github.test/",
		HTTPClient: httpClient,
	})
	if err != nil {
		t.Fatalf("create test GitHub client: %v", err)
	}
	return client
}

func TestCreateAndSearchIssues(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/repos/acme/demo/issues":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if body["title"] != "Fix panic" {
				t.Fatalf("unexpected title: %v", body["title"])
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"number":42,"title":"Fix panic","html_url":"https://github.com/acme/demo/issues/42"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/search/issues":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[{"number":42,"title":"Fix panic"},{"number":43,"title":"PR item","pull_request":{"url":"https://api.github.com/repos/acme/demo/pulls/43"}}]}`))
		default:
			http.NotFound(w, r)
		}
	})

	ref := RepositoryRef{Owner: "acme", Name: "demo"}
	issue, err := client.CreateIssue(context.Background(), ref, NewIssue{
		Title:  "Fix panic",
		Body:   "Details",
		Labels: []string{"bug"},
	})
	if err != nil {
		t.Fatalf("CreateIssue failed: %v", err)
	}
	if issue.GetNumber() != 42 {
		t.Fatalf("expected issue #42, got %d", issue.GetNumber())
	}

	found, err := client.SearchIssues(context.Background(), "repo:acme/demo Fix", PageOptions{PerPage: 10})
	if err != nil {
		t.Fatalf("SearchIssues failed: %v", err)
	}
	if len(found) != 1 || found[0].GetNumber() != 42 {
		t.Fatalf("expected 1 filtered issue #42, got %+v", found)
	}
}

func TestReleasesAndWorkflows(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/repos/acme/demo/releases/generate-notes":
			_, _ = w.Write([]byte(`{"name":"v1.2.0","body":"## What's Changed\n* fix bug"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/repos/acme/demo/releases":
			_, _ = w.Write([]byte(`{"id":99,"tag_name":"v1.2.0","name":"v1.2.0","html_url":"https://github.com/acme/demo/releases/tag/v1.2.0"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/demo/releases/latest":
			_, _ = w.Write([]byte(`{"id":99,"tag_name":"v1.2.0"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/demo/releases/tags/v1.2.0":
			_, _ = w.Write([]byte(`{"id":99,"tag_name":"v1.2.0"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/demo/actions/workflows":
			_, _ = w.Write([]byte(`{"total_count":1,"workflows":[{"id":7,"name":"Release","path":".github/workflows/release.yml"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/demo/tags":
			_, _ = w.Write([]byte(`[{"name":"v1.2.0"}]`))
		default:
			http.NotFound(w, r)
		}
	})

	ref := RepositoryRef{Owner: "acme", Name: "demo"}
	notes, err := client.GenerateReleaseNotes(context.Background(), ref, ReleaseNotesInput{TagName: "v1.2.0"})
	if err != nil || notes.GetName() != "v1.2.0" {
		t.Fatalf("GenerateReleaseNotes failed: %v, notes=%+v", err, notes)
	}
	release, err := client.CreateRelease(context.Background(), ref, NewRelease{
		TagName:              "v1.2.0",
		Name:                 "v1.2.0",
		Body:                 notes.GetBody(),
		GenerateReleaseNotes: false,
	})
	if err != nil || release.GetID() != 99 {
		t.Fatalf("CreateRelease failed: %v, release=%+v", err, release)
	}
	latest, err := client.GetLatestRelease(context.Background(), ref)
	if err != nil || latest.GetTagName() != "v1.2.0" {
		t.Fatalf("GetLatestRelease failed: %v", err)
	}
	byTag, err := client.GetReleaseByTag(context.Background(), ref, "v1.2.0")
	if err != nil || byTag.GetID() != 99 {
		t.Fatalf("GetReleaseByTag failed: %v", err)
	}
	workflows, err := client.ListWorkflows(context.Background(), ref, PageOptions{})
	if err != nil || len(workflows.Workflows) != 1 {
		t.Fatalf("ListWorkflows failed: %v", err)
	}
	tags, err := client.ListTags(context.Background(), ref, PageOptions{})
	if err != nil || len(tags) != 1 || tags[0].GetName() != "v1.2.0" {
		t.Fatalf("ListTags failed: %v", err)
	}
}

func TestWaitForForkPollsUntilReady(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/bot/demo" {
			http.NotFound(w, r)
			return
		}
		if attempts.Add(1) < 3 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"demo","owner":{"login":"bot"}}`))
	})

	repo, err := client.WaitForFork(context.Background(), RepositoryRef{Owner: "bot", Name: "demo"}, 5*time.Millisecond, time.Second)
	if err != nil {
		t.Fatalf("WaitForFork failed: %v", err)
	}
	if repo.GetOwner().GetLogin() != "bot" {
		t.Fatalf("unexpected fork owner: %s", repo.GetOwner().GetLogin())
	}
	if attempts.Load() < 3 {
		t.Fatalf("expected >= 3 attempts, got %d", attempts.Load())
	}
}
