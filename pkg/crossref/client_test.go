package crossref_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"library-api/pkg/crossref"
)

func TestSearchWorks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/works" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("User-Agent"); got != "TestApp/1.0 (mailto:dev@example.com)" {
			t.Fatalf("unexpected User-Agent: %q", got)
		}
		q := r.URL.Query()
		if q.Get("query") != "golang" || q.Get("rows") != "5" || q.Get("offset") != "5" {
			t.Fatalf("unexpected query params: %s", r.URL.RawQuery)
		}
		if q.Get("filter") != "type:book" || q.Get("mailto") != "dev@example.com" {
			t.Fatalf("expected filter=type:book and mailto, got: %s", r.URL.RawQuery)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status": "ok",
			"message": {
				"total-results": 1,
				"items": [
					{
						"DOI": "10.1007/978-1-4842-0000-1",
						"title": ["Practical Go Programming"],
						"type": "book",
						"author": [{"given": "Alan", "family": "Donovan"}],
						"publisher": "Springer",
						"ISBN": ["978-1-4842-0000-1"],
						"subject": ["Computer Science"],
						"issued": {"date-parts": [[2021, 5, 1]]},
						"URL": "https://doi.org/10.1007/978-1-4842-0000-1"
					}
				]
			}
		}`))
	}))
	defer srv.Close()

	client := crossref.NewClient(srv.URL, "dev@example.com", "TestApp/1.0 (mailto:dev@example.com)", 5*time.Second)
	res, err := client.SearchWorks(context.Background(), "golang", "book", 5, 2)
	if err != nil {
		t.Fatalf("SearchWorks failed: %v", err)
	}
	if res.Total != 1 || len(res.Works) != 1 {
		t.Fatalf("unexpected search result: %+v", res)
	}
	w := res.Works[0]
	if w.DOI != "10.1007/978-1-4842-0000-1" || w.Title != "Practical Go Programming" || w.PublishedYear != 2021 {
		t.Fatalf("unexpected work item: %+v", w)
	}
	if len(w.Authors) != 1 || w.Authors[0] != "Alan Donovan" {
		t.Fatalf("unexpected authors: %+v", w.Authors)
	}
}

func TestGetWorkByDOI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/works/10.1037/0003-066X.59.1.29" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"status": "ok",
				"message": {
					"DOI": "10.1037/0003-066X.59.1.29",
					"title": ["How the Mind Works"],
					"type": "journal-article",
					"author": [{"given": "Steven", "family": "Pinker"}],
					"publisher": "APA",
					"subject": ["Psychology"],
					"issued": {"date-parts": [[2004, 1]]},
					"URL": "https://doi.org/10.1037/0003-066X.59.1.29"
				}
			}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	client := crossref.NewClient(srv.URL, "dev@example.com", "", 5*time.Second)

	detail, err := client.GetWorkByDOI(context.Background(), "10.1037/0003-066X.59.1.29")
	if err != nil {
		t.Fatalf("GetWorkByDOI failed: %v", err)
	}
	if detail.Title != "How the Mind Works" || detail.PublishedYear != 2004 {
		t.Fatalf("unexpected work detail: %+v", detail)
	}

	_, err = client.GetWorkByDOI(context.Background(), "10.9999/not-found")
	if !errors.Is(err, crossref.ErrWorkNotFound) {
		t.Fatalf("expected ErrWorkNotFound, got %v", err)
	}
}
