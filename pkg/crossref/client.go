package crossref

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
	ErrWorkNotFound = errors.New("work not found in Crossref")
	ErrUpstream     = errors.New("failed to fetch data from Crossref")
)

type Client interface {
	SearchWorks(ctx context.Context, query, workType string, limit, page int) (*SearchResult, error)
	GetWorkByDOI(ctx context.Context, doi string) (*WorkDetail, error)
}

type SearchResult struct {
	Total int          `json:"total"`
	Page  int          `json:"halaman"`
	Limit int          `json:"batas"`
	Works []WorkDetail `json:"daftar_karya"`
}

type WorkDetail struct {
	DOI           string   `json:"doi"`
	Title         string   `json:"judul"`
	Type          string   `json:"tipe,omitempty"`
	Authors       []string `json:"penulis"`
	Publisher     string   `json:"penerbit,omitempty"`
	PublishedYear int      `json:"tahun_terbit,omitempty"`
	ISBNs         []string `json:"isbn,omitempty"`
	Subjects      []string `json:"subjek,omitempty"`
	URL           string   `json:"url,omitempty"`
}

type httpClient struct {
	baseURL    string
	mailto     string
	userAgent  string
	httpClient *http.Client
}

func NewClient(baseURL, mailto, userAgent string, timeout time.Duration) Client {
	if baseURL == "" {
		baseURL = "https://api.crossref.org"
	}
	if userAgent == "" {
		if mailto != "" {
			userAgent = fmt.Sprintf("LibraryAPI/1.0 (mailto:%s)", mailto)
		} else {
			userAgent = "LibraryAPI/1.0"
		}
	}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	return &httpClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		mailto:     strings.TrimSpace(mailto),
		userAgent:  userAgent,
		httpClient: &http.Client{Timeout: timeout},
	}
}

type rawDate struct {
	DateParts [][]*int `json:"date-parts"`
}

type rawAuthor struct {
	Given  string `json:"given"`
	Family string `json:"family"`
	Name   string `json:"name"`
}

type rawWork struct {
	DOI       string      `json:"DOI"`
	Title     []string    `json:"title"`
	Type      string      `json:"type"`
	Author    []rawAuthor `json:"author"`
	Publisher string      `json:"publisher"`
	ISBN      []string    `json:"ISBN"`
	Subject   []string    `json:"subject"`
	URL       string      `json:"URL"`
	Issued    rawDate     `json:"issued"`
	Published rawDate     `json:"published"`
}

type rawSearchEnvelope struct {
	Status  string `json:"status"`
	Message struct {
		TotalResults int       `json:"total-results"`
		Items        []rawWork `json:"items"`
	} `json:"message"`
}

type rawWorkEnvelope struct {
	Status  string  `json:"status"`
	Message rawWork `json:"message"`
}

func (c *httpClient) SearchWorks(ctx context.Context, query, workType string, limit, page int) (*SearchResult, error) {
	offset := (page - 1) * limit
	params := url.Values{}
	params.Set("query", query)
	params.Set("rows", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))
	if workType = strings.TrimSpace(workType); workType != "" {
		params.Set("filter", "type:"+workType)
	}
	if c.mailto != "" {
		params.Set("mailto", c.mailto)
	}

	endpoint := fmt.Sprintf("%s/works?%s", c.baseURL, params.Encode())

	var raw rawSearchEnvelope
	if err := c.doGET(ctx, endpoint, &raw); err != nil {
		return nil, err
	}

	works := make([]WorkDetail, 0, len(raw.Message.Items))
	for _, item := range raw.Message.Items {
		works = append(works, mapRawWork(item))
	}

	return &SearchResult{
		Total: raw.Message.TotalResults,
		Page:  page,
		Limit: limit,
		Works: works,
	}, nil
}

func (c *httpClient) GetWorkByDOI(ctx context.Context, doi string) (*WorkDetail, error) {
	cleaned := strings.TrimSpace(doi)
	endpoint := fmt.Sprintf("%s/works/%s", c.baseURL, url.PathEscape(cleaned))
	if c.mailto != "" {
		endpoint += "?mailto=" + url.QueryEscape(c.mailto)
	}

	var raw rawWorkEnvelope
	if err := c.doGET(ctx, endpoint, &raw); err != nil {
		return nil, err
	}

	if raw.Message.DOI == "" && len(raw.Message.Title) == 0 {
		return nil, ErrWorkNotFound
	}

	detail := mapRawWork(raw.Message)
	return &detail, nil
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

	if resp.StatusCode == http.StatusNotFound {
		return ErrWorkNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: unexpected status %d", ErrUpstream, resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("%w: decode response: %v", ErrUpstream, err)
	}

	return nil
}

func mapRawWork(raw rawWork) WorkDetail {
	title := ""
	if len(raw.Title) > 0 {
		title = strings.TrimSpace(raw.Title[0])
	}

	authors := make([]string, 0, len(raw.Author))
	for _, a := range raw.Author {
		fullName := strings.TrimSpace(strings.TrimSpace(a.Given) + " " + strings.TrimSpace(a.Family))
		if fullName == "" {
			fullName = strings.TrimSpace(a.Name)
		}
		if fullName != "" {
			authors = append(authors, fullName)
		}
	}

	year := extractYear(raw.Issued)
	if year == 0 {
		year = extractYear(raw.Published)
	}

	return WorkDetail{
		DOI:           raw.DOI,
		Title:         title,
		Type:          raw.Type,
		Authors:       authors,
		Publisher:     strings.TrimSpace(raw.Publisher),
		PublishedYear: year,
		ISBNs:         sliceCap(raw.ISBN, 5),
		Subjects:      sliceCap(raw.Subject, 10),
		URL:           raw.URL,
	}
}

func extractYear(d rawDate) int {
	if len(d.DateParts) == 0 || len(d.DateParts[0]) == 0 || d.DateParts[0][0] == nil {
		return 0
	}
	return *d.DateParts[0][0]
}

func sliceCap(in []string, max int) []string {
	if len(in) <= max {
		return in
	}
	return in[:max]
}
