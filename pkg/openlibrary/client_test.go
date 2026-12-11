package openlibrary_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"library-api/pkg/openlibrary"
)

func TestSearchBooks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search.json" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("User-Agent"); got != "TestApp/1.0" {
			t.Fatalf("expected User-Agent TestApp/1.0, got %q", got)
		}
		if got := r.URL.Query().Get("q"); got != "gatsby" {
			t.Fatalf("expected q=gatsby, got %q", got)
		}
		if r.URL.Query().Get("fields") == "" {
			t.Fatal("expected fields query parameter to be set")
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"numFound": 1,
			"docs": [
				{
					"key": "/works/OL468431W",
					"title": "The Great Gatsby",
					"author_name": ["F. Scott Fitzgerald"],
					"first_publish_year": 1925,
					"isbn": ["9780743273565"],
					"cover_i": 8431649,
					"subject": ["Classic Fiction"]
				}
			]
		}`))
	}))
	defer srv.Close()

	client := openlibrary.NewClient(srv.URL, "TestApp/1.0", 5*time.Second)
	res, err := client.SearchBooks(context.Background(), "gatsby", 10, 1)
	if err != nil {
		t.Fatalf("SearchBooks failed: %v", err)
	}
	if res.Total != 1 || len(res.Books) != 1 {
		t.Fatalf("unexpected search result: %+v", res)
	}
	book := res.Books[0]
	if book.Title != "The Great Gatsby" || book.CoverURL != "https://covers.openlibrary.org/b/id/8431649-M.jpg" {
		t.Fatalf("unexpected book item: %+v", book)
	}
}

func TestGetBookByISBN(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/books" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		bibkeys := r.URL.Query().Get("bibkeys")
		w.Header().Set("Content-Type", "application/json")

		if bibkeys == "ISBN:9780743273565" {
			_, _ = w.Write([]byte(`{
				"ISBN:9780743273565": {
					"key": "/books/OL33694M",
					"url": "https://openlibrary.org/books/OL33694M/The_Great_Gatsby",
					"title": "The Great Gatsby",
					"authors": [{"name": "F. Scott Fitzgerald"}],
					"publishers": [{"name": "Scribner"}],
					"subjects": [{"name": "Fiction"}],
					"publish_date": "2004",
					"number_of_pages": 180,
					"cover": {"medium": "https://covers.openlibrary.org/b/id/8431649-M.jpg"}
				}
			}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := openlibrary.NewClient(srv.URL, "TestApp/1.0", 5*time.Second)

	detail, err := client.GetBookByISBN(context.Background(), "978-0-7432-7356-5")
	if err != nil {
		t.Fatalf("GetBookByISBN failed: %v", err)
	}
	if detail.Title != "The Great Gatsby" || detail.ISBN != "9780743273565" || len(detail.Authors) != 1 {
		t.Fatalf("unexpected book detail: %+v", detail)
	}

	_, err = client.GetBookByISBN(context.Background(), "0000000000")
	if !errors.Is(err, openlibrary.ErrBookNotFound) {
		t.Fatalf("expected ErrBookNotFound, got %v", err)
	}
}
