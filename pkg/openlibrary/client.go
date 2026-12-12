package openlibrary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	ErrBookNotFound = errors.New("book not found in Open Library")
	ErrUpstream     = errors.New("failed to fetch data from Open Library")
)

type Client interface {
	SearchBooks(ctx context.Context, query string, limit, page int) (*SearchResult, error)
	GetBookByISBN(ctx context.Context, isbn string) (*BookDetail, error)
}

type SearchResult struct {
	Total int          `json:"total"`
	Page  int          `json:"halaman"`
	Limit int          `json:"batas"`
	Books []SearchItem `json:"daftar_buku"`
}

type SearchItem struct {
	Key              string   `json:"kunci"`
	Title            string   `json:"judul"`
	Authors          []string `json:"penulis"`
	FirstPublishYear int      `json:"tahun_terbit_pertama,omitempty"`
	ISBNs            []string `json:"isbn,omitempty"`
	Subjects         []string `json:"subjek,omitempty"`
	CoverURL         string   `json:"url_sampul,omitempty"`
}

type BookDetail struct {
	Key           string   `json:"kunci"`
	ISBN          string   `json:"isbn"`
	Title         string   `json:"judul"`
	Subtitle      string   `json:"subjudul,omitempty"`
	Authors       []string `json:"penulis"`
	Publishers    []string `json:"penerbit,omitempty"`
	Subjects      []string `json:"subjek,omitempty"`
	PublishDate   string   `json:"tanggal_terbit,omitempty"`
	NumberOfPages int      `json:"jumlah_halaman,omitempty"`
	CoverURL      string   `json:"url_sampul,omitempty"`
	InfoURL       string   `json:"url_info,omitempty"`
}

type httpClient struct {
	baseURL    string
	userAgent  string
	httpClient *http.Client
}

func NewClient(baseURL, userAgent string, timeout time.Duration) Client {
	if baseURL == "" {
		baseURL = "https://openlibrary.org"
	}
	if userAgent == "" {
		userAgent = "LibraryAPI/1.0 (library-api@local)"
	}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	return &httpClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		userAgent:  userAgent,
		httpClient: &http.Client{Timeout: timeout},
	}
}

type rawSearchResponse struct {
	NumFound int `json:"numFound"`
	Docs     []struct {
		Key              string   `json:"key"`
		Title            string   `json:"title"`
		AuthorName       []string `json:"author_name"`
		FirstPublishYear int      `json:"first_publish_year"`
		ISBN             []string `json:"isbn"`
		CoverID          int      `json:"cover_i"`
		Subject          []string `json:"subject"`
	} `json:"docs"`
}

func (c *httpClient) SearchBooks(ctx context.Context, query string, limit, page int) (*SearchResult, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", strconv.Itoa(limit))
	params.Set("page", strconv.Itoa(page))
	params.Set("fields", "key,title,author_name,first_publish_year,isbn,cover_i,subject")

	endpoint := fmt.Sprintf("%s/search.json?%s", c.baseURL, params.Encode())

	var raw rawSearchResponse
	if err := c.doGET(ctx, endpoint, &raw); err != nil {
		return nil, err
	}

	books := make([]SearchItem, 0, len(raw.Docs))
	for _, doc := range raw.Docs {
		item := SearchItem{
			Key:              doc.Key,
			Title:            doc.Title,
			Authors:          doc.AuthorName,
			FirstPublishYear: doc.FirstPublishYear,
			ISBNs:            sliceCap(doc.ISBN, 5),
			Subjects:         sliceCap(doc.Subject, 5),
		}
		if doc.CoverID > 0 {
			item.CoverURL = fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-M.jpg", doc.CoverID)
		}
		books = append(books, item)
	}

	return &SearchResult{
		Total: raw.NumFound,
		Page:  page,
		Limit: limit,
		Books: books,
	}, nil
}

type rawBookData struct {
	Key           string `json:"key"`
	URL           string `json:"url"`
	Title         string `json:"title"`
	Subtitle      string `json:"subtitle"`
	PublishDate   string `json:"publish_date"`
	NumberOfPages int    `json:"number_of_pages"`
	Authors       []struct {
		Name string `json:"name"`
	} `json:"authors"`
	Publishers []struct {
		Name string `json:"name"`
	} `json:"publishers"`
	Subjects []struct {
		Name string `json:"name"`
	} `json:"subjects"`
	Cover struct {
		Small  string `json:"small"`
		Medium string `json:"medium"`
		Large  string `json:"large"`
	} `json:"cover"`
}

func (c *httpClient) GetBookByISBN(ctx context.Context, isbn string) (*BookDetail, error) {
	cleaned := cleanISBN(isbn)
	bibkey := "ISBN:" + cleaned

	params := url.Values{}
	params.Set("bibkeys", bibkey)
	params.Set("jscmd", "data")
	params.Set("format", "json")

	endpoint := fmt.Sprintf("%s/api/books?%s", c.baseURL, params.Encode())

	var raw map[string]rawBookData
	if err := c.doGET(ctx, endpoint, &raw); err != nil {
		return nil, err
	}

	entry, ok := raw[bibkey]
	if !ok {
		return nil, ErrBookNotFound
	}

	authors := make([]string, 0, len(entry.Authors))
	for _, a := range entry.Authors {
		if a.Name != "" {
			authors = append(authors, a.Name)
		}
	}

	publishers := make([]string, 0, len(entry.Publishers))
	for _, p := range entry.Publishers {
		if p.Name != "" {
			publishers = append(publishers, p.Name)
		}
	}

	subjects := make([]string, 0, len(entry.Subjects))
	for _, s := range entry.Subjects {
		if s.Name != "" && len(subjects) < 10 {
			subjects = append(subjects, s.Name)
		}
	}

	coverURL := entry.Cover.Medium
	if coverURL == "" {
		coverURL = entry.Cover.Large
	}
	if coverURL == "" {
		coverURL = entry.Cover.Small
	}

	return &BookDetail{
		Key:           entry.Key,
		ISBN:          cleaned,
		Title:         entry.Title,
		Subtitle:      entry.Subtitle,
		Authors:       authors,
		Publishers:    publishers,
		Subjects:      subjects,
		PublishDate:   entry.PublishDate,
		NumberOfPages: entry.NumberOfPages,
		CoverURL:      coverURL,
		InfoURL:       entry.URL,
	}, nil
}

func (c *httpClient) doGET(ctx context.Context, endpoint string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: unexpected status %d", ErrUpstream, resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("%w: decode response: %v", ErrUpstream, err)
	}

	return nil
}

func cleanISBN(raw string) string {
	replacer := strings.NewReplacer("-", "", " ", "")
	return replacer.Replace(strings.TrimSpace(raw))
}

func sliceCap(in []string, max int) []string {
	if len(in) <= max {
		return in
	}
	return in[:max]
}
