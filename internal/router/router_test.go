package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"library-api/internal/handler"
	"library-api/internal/model"
	"library-api/internal/repository"
	"library-api/internal/router"
	"library-api/internal/service"
	"library-api/pkg/crossref"
	jwtpkg "library-api/pkg/jwt"
	"library-api/pkg/openlibrary"
)

// --- In-memory repositories for deterministic full-stack HTTP tests ---

type memStore struct {
	users       map[uint]*model.User
	authors     map[uint]*model.Author
	categories  map[uint]*model.Category
	books       map[uint]*model.Book
	borrowings  map[uint]*model.Borrowing
	nextUserID  uint
	nextAuthID  uint
	nextCatID   uint
	nextBookID  uint
	nextBorrID  uint
}

func newMemStore() *memStore {
	return &memStore{
		users:      make(map[uint]*model.User),
		authors:    make(map[uint]*model.Author),
		categories: make(map[uint]*model.Category),
		books:      make(map[uint]*model.Book),
		borrowings: make(map[uint]*model.Borrowing),
		nextUserID: 1,
		nextAuthID: 1,
		nextCatID:  1,
		nextBookID: 1,
		nextBorrID: 1,
	}
}

// UserRepository
func (s *memStore) Create(_ context.Context, u *model.User) error {
	for _, existing := range s.users {
		if strings.EqualFold(existing.Email, u.Email) {
			return repository.ErrDuplicate
		}
	}
	u.ID = s.nextUserID
	s.nextUserID++
	cp := *u
	s.users[u.ID] = &cp
	return nil
}

func (s *memStore) FindByEmail(_ context.Context, email string) (*model.User, error) {
	for _, u := range s.users {
		if strings.EqualFold(u.Email, email) {
			cp := *u
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (s *memStore) FindByID(_ context.Context, id uint) (*model.User, error) {
	u, ok := s.users[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

// AuthorRepository
type memAuthorRepo struct{ s *memStore }

func (r *memAuthorRepo) FindAll(_ context.Context) ([]model.Author, error) {
	out := make([]model.Author, 0, len(r.s.authors))
	for _, a := range r.s.authors {
		out = append(out, *a)
	}
	return out, nil
}

func (r *memAuthorRepo) FindByID(_ context.Context, id uint) (*model.Author, error) {
	a, ok := r.s.authors[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *memAuthorRepo) FindByName(_ context.Context, name string) (*model.Author, error) {
	for _, a := range r.s.authors {
		if strings.EqualFold(a.Name, name) {
			cp := *a
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *memAuthorRepo) Create(_ context.Context, a *model.Author) error {
	a.ID = r.s.nextAuthID
	r.s.nextAuthID++
	cp := *a
	r.s.authors[a.ID] = &cp
	return nil
}

func (r *memAuthorRepo) Update(_ context.Context, a *model.Author) error {
	if _, ok := r.s.authors[a.ID]; !ok {
		return repository.ErrNotFound
	}
	cp := *a
	r.s.authors[a.ID] = &cp
	return nil
}

func (r *memAuthorRepo) Delete(_ context.Context, id uint) error {
	if _, ok := r.s.authors[id]; !ok {
		return repository.ErrNotFound
	}
	for _, b := range r.s.books {
		if b.AuthorID == id {
			return repository.ErrForeignKeyConflict
		}
	}
	delete(r.s.authors, id)
	return nil
}

// CategoryRepository
type memCategoryRepo struct{ s *memStore }

func (r *memCategoryRepo) FindAll(_ context.Context) ([]model.Category, error) {
	out := make([]model.Category, 0, len(r.s.categories))
	for _, c := range r.s.categories {
		out = append(out, *c)
	}
	return out, nil
}

func (r *memCategoryRepo) FindByID(_ context.Context, id uint) (*model.Category, error) {
	c, ok := r.s.categories[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *c
	return &cp, nil
}

func (r *memCategoryRepo) FindByName(_ context.Context, name string) (*model.Category, error) {
	for _, c := range r.s.categories {
		if strings.EqualFold(c.Name, name) {
			cp := *c
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *memCategoryRepo) Create(_ context.Context, c *model.Category) error {
	for _, existing := range r.s.categories {
		if strings.EqualFold(existing.Name, c.Name) {
			return repository.ErrDuplicate
		}
	}
	c.ID = r.s.nextCatID
	r.s.nextCatID++
	cp := *c
	r.s.categories[c.ID] = &cp
	return nil
}

func (r *memCategoryRepo) Update(_ context.Context, c *model.Category) error {
	if _, ok := r.s.categories[c.ID]; !ok {
		return repository.ErrNotFound
	}
	for _, existing := range r.s.categories {
		if existing.ID != c.ID && strings.EqualFold(existing.Name, c.Name) {
			return repository.ErrDuplicate
		}
	}
	cp := *c
	r.s.categories[c.ID] = &cp
	return nil
}

func (r *memCategoryRepo) Delete(_ context.Context, id uint) error {
	if _, ok := r.s.categories[id]; !ok {
		return repository.ErrNotFound
	}
	for _, b := range r.s.books {
		if b.CategoryID == id {
			return repository.ErrForeignKeyConflict
		}
	}
	delete(r.s.categories, id)
	return nil
}

// BookRepository
type memBookRepo struct{ s *memStore }

func (r *memBookRepo) hydrate(b *model.Book) model.Book {
	cp := *b
	if a, ok := r.s.authors[b.AuthorID]; ok {
		ac := *a
		cp.Author = &ac
	}
	if c, ok := r.s.categories[b.CategoryID]; ok {
		cc := *c
		cp.Category = &cc
	}
	return cp
}

func (r *memBookRepo) FindAll(_ context.Context, f repository.BookFilter) ([]model.Book, error) {
	out := make([]model.Book, 0)
	for _, b := range r.s.books {
		if f.AuthorID > 0 && b.AuthorID != f.AuthorID {
			continue
		}
		if f.CategoryID > 0 && b.CategoryID != f.CategoryID {
			continue
		}
		if q := strings.ToLower(strings.TrimSpace(f.Search)); q != "" {
			if !strings.Contains(strings.ToLower(b.Title), q) && !strings.Contains(strings.ToLower(b.ISBN), q) {
				continue
			}
		}
		out = append(out, r.hydrate(b))
	}
	return out, nil
}

func (r *memBookRepo) FindByID(_ context.Context, id uint) (*model.Book, error) {
	b, ok := r.s.books[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	h := r.hydrate(b)
	return &h, nil
}

func (r *memBookRepo) FindByISBN(_ context.Context, isbn string) (*model.Book, error) {
	for _, b := range r.s.books {
		if b.ISBN == isbn {
			h := r.hydrate(b)
			return &h, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *memBookRepo) Create(_ context.Context, b *model.Book) error {
	for _, existing := range r.s.books {
		if existing.ISBN == b.ISBN {
			return repository.ErrDuplicate
		}
	}
	b.ID = r.s.nextBookID
	r.s.nextBookID++
	cp := *b
	r.s.books[b.ID] = &cp
	*b = r.hydrate(&cp)
	return nil
}

func (r *memBookRepo) Update(_ context.Context, b *model.Book) error {
	if _, ok := r.s.books[b.ID]; !ok {
		return repository.ErrNotFound
	}
	for _, existing := range r.s.books {
		if existing.ID != b.ID && existing.ISBN == b.ISBN {
			return repository.ErrDuplicate
		}
	}
	cp := *b
	r.s.books[b.ID] = &cp
	*b = r.hydrate(&cp)
	return nil
}

func (r *memBookRepo) Delete(_ context.Context, id uint) error {
	if _, ok := r.s.books[id]; !ok {
		return repository.ErrNotFound
	}
	for _, br := range r.s.borrowings {
		if br.BookID == id {
			return repository.ErrForeignKeyConflict
		}
	}
	delete(r.s.books, id)
	return nil
}

// BorrowingRepository
type memBorrowingRepo struct{ s *memStore }

func (r *memBorrowingRepo) hydrate(b *model.Borrowing) model.Borrowing {
	cp := *b
	if u, ok := r.s.users[b.UserID]; ok {
		uc := *u
		cp.User = &uc
	}
	if bk, ok := r.s.books[b.BookID]; ok {
		bc := *bk
		cp.Book = &bc
	}
	return cp
}

func (r *memBorrowingRepo) FindAll(_ context.Context) ([]model.Borrowing, error) {
	out := make([]model.Borrowing, 0, len(r.s.borrowings))
	for _, b := range r.s.borrowings {
		out = append(out, r.hydrate(b))
	}
	return out, nil
}

func (r *memBorrowingRepo) FindByUserID(_ context.Context, userID uint) ([]model.Borrowing, error) {
	out := make([]model.Borrowing, 0)
	for _, b := range r.s.borrowings {
		if b.UserID == userID {
			out = append(out, r.hydrate(b))
		}
	}
	return out, nil
}

func (r *memBorrowingRepo) FindByID(_ context.Context, id uint) (*model.Borrowing, error) {
	b, ok := r.s.borrowings[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	h := r.hydrate(b)
	return &h, nil
}

func (r *memBorrowingRepo) Create(_ context.Context, b *model.Borrowing) error {
	book, ok := r.s.books[b.BookID]
	if !ok {
		return repository.ErrNotFound
	}
	if book.Stock <= 0 {
		return repository.ErrOutOfStock
	}
	book.Stock--
	b.ID = r.s.nextBorrID
	r.s.nextBorrID++
	cp := *b
	r.s.borrowings[b.ID] = &cp
	*b = r.hydrate(&cp)
	return nil
}

func (r *memBorrowingRepo) Update(_ context.Context, b *model.Borrowing, stockDelta int) error {
	if _, ok := r.s.borrowings[b.ID]; !ok {
		return repository.ErrNotFound
	}
	book := r.s.books[b.BookID]
	if book.Stock+stockDelta < 0 {
		return repository.ErrOutOfStock
	}
	book.Stock += stockDelta
	cp := *b
	r.s.borrowings[b.ID] = &cp
	*b = r.hydrate(&cp)
	return nil
}

func (r *memBorrowingRepo) Delete(_ context.Context, id uint, restoreStock bool, bookID uint) error {
	if _, ok := r.s.borrowings[id]; !ok {
		return repository.ErrNotFound
	}
	delete(r.s.borrowings, id)
	if restoreStock {
		if book, ok := r.s.books[bookID]; ok {
			book.Stock++
		}
	}
	return nil
}

// Stub Open Library client
type stubOpenLibraryClient struct{}

func (s *stubOpenLibraryClient) SearchBooks(_ context.Context, query string, limit, page int) (*openlibrary.SearchResult, error) {
	return &openlibrary.SearchResult{
		Total: 1,
		Page:  page,
		Limit: limit,
		Books: []openlibrary.SearchItem{
			{Key: "/works/OL1W", Title: "Result for " + query, Authors: []string{"Test Author"}},
		},
	}, nil
}

func (s *stubOpenLibraryClient) GetBookByISBN(_ context.Context, isbn string) (*openlibrary.BookDetail, error) {
	if isbn == "9780743273565" {
		return &openlibrary.BookDetail{
			Key:         "/books/OL33694M",
			ISBN:        isbn,
			Title:       "The Great Gatsby",
			Authors:     []string{"F. Scott Fitzgerald"},
			Subjects:    []string{"Classic Fiction"},
			PublishDate: "September 2004",
		}, nil
	}
	return nil, openlibrary.ErrBookNotFound
}

// Stub Crossref client
type stubCrossrefClient struct{}

func (s *stubCrossrefClient) SearchWorks(_ context.Context, query, workType string, limit, page int) (*crossref.SearchResult, error) {
	return &crossref.SearchResult{
		Total: 1,
		Page:  page,
		Limit: limit,
		Works: []crossref.WorkDetail{
			{
				DOI:           "10.1007/978-3-319-12345-6",
				Title:         "Crossref result for " + query,
				Type:          workType,
				Authors:       []string{"Jane Doe"},
				PublishedYear: 2022,
			},
		},
	}, nil
}

func (s *stubCrossrefClient) GetWorkByDOI(_ context.Context, doi string) (*crossref.WorkDetail, error) {
	if doi == "10.1007/978-3-319-12345-6" {
		return &crossref.WorkDetail{
			DOI:           doi,
			Title:         "Clean Software Systems",
			Type:          "book",
			Authors:       []string{"Martin Fowler"},
			Publisher:     "Springer",
			PublishedYear: 2022,
			ISBNs:         []string{"978-3-319-12345-6"},
			Subjects:      []string{"Software Engineering"},
			URL:           "https://doi.org/" + doi,
		}, nil
	}
	return nil, crossref.ErrWorkNotFound
}

func newTestApp() (http.Handler, *memStore) {
	store := newMemStore()
	jwtMgr := jwtpkg.NewManager("router-test-secret", time.Hour)

	authorRepo := &memAuthorRepo{s: store}
	categoryRepo := &memCategoryRepo{s: store}
	bookRepo := &memBookRepo{s: store}
	borrowingRepo := &memBorrowingRepo{s: store}

	authSvc := service.NewAuthService(store, jwtMgr)
	authorSvc := service.NewAuthorService(authorRepo)
	categorySvc := service.NewCategoryService(categoryRepo)
	bookSvc := service.NewBookService(bookRepo, authorRepo, categoryRepo)
	borrowingSvc := service.NewBorrowingService(borrowingRepo, bookRepo)
	olSvc := service.NewOpenLibraryService(&stubOpenLibraryClient{}, bookRepo, authorRepo, categoryRepo)
	crSvc := service.NewCrossrefService(&stubCrossrefClient{}, bookRepo, authorRepo, categoryRepo)

	h := router.New(router.Handlers{
		Health:      handler.NewHealthHandler(),
		Auth:        handler.NewAuthHandler(authSvc),
		Author:      handler.NewAuthorHandler(authorSvc),
		Category:    handler.NewCategoryHandler(categorySvc),
		Book:        handler.NewBookHandler(bookSvc),
		Borrowing:   handler.NewBorrowingHandler(borrowingSvc),
		OpenLibrary: handler.NewOpenLibraryHandler(olSvc),
		Crossref:    handler.NewCrossrefHandler(crSvc),
	}, jwtMgr)

	return h, store
}

func doReq(r http.Handler, method, target, token, body string) *httptest.ResponseRecorder {
	var buf *bytes.Buffer
	if body != "" {
		buf = bytes.NewBufferString(body)
	} else {
		buf = &bytes.Buffer{}
	}
	req := httptest.NewRequest(method, target, buf)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func registerUser(t *testing.T, r http.Handler, name, email string) string {
	t.Helper()
	rec := doReq(r, http.MethodPost, "/api/v1/auth/register", "", fmt.Sprintf(`{"nama":%q,"email":%q,"kata_sandi":"password123"}`, name, email))
	if rec.Code != http.StatusCreated {
		t.Fatalf("register %s expected 201, got %d: %s", email, rec.Code, rec.Body.String())
	}
	var env struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	return env.Data.Token
}

func TestHealthAndAuthFlow(t *testing.T) {
	r, _ := newTestApp()

	if rec := doReq(r, http.MethodGet, "/health", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("GET /health expected 200, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/auth/me", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/auth/me without token expected 401, got %d", rec.Code)
	}

	token := registerUser(t, r, "Siti", "siti@example.com")

	if rec := doReq(r, http.MethodGet, "/api/v1/auth/me", token, ""); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me with token expected 200, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodPost, "/api/v1/auth/login", "", `{"email":"siti@example.com","kata_sandi":"password123"}`); rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/login expected 200, got %d", rec.Code)
	}
}

func TestFullLibraryCRUDAndStockFlow(t *testing.T) {
	r, store := newTestApp()
	tokenA := registerUser(t, r, "Alice", "alice@example.com")
	tokenB := registerUser(t, r, "Bob", "bob@example.com")

	// 1. Authors (penulis) CRUD
	rec := doReq(r, http.MethodPost, "/api/v1/authors", tokenA, `{"nama":"Pramoedya Ananta Toer","kewarganegaraan":"Indonesia"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create author expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(r, http.MethodPut, "/api/v1/authors/1", tokenA, `{"nama":"Pramoedya A. Toer","biografi":"Novelis","kewarganegaraan":"Indonesia"}`); rec.Code != http.StatusOK {
		t.Fatalf("update author expected 200, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/authors", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("list authors expected 200, got %d", rec.Code)
	}

	// 2. Categories (kategori) CRUD + duplicate protection
	if rec := doReq(r, http.MethodPost, "/api/v1/categories", tokenA, `{"nama":"Fiksi Sejarah","deskripsi":"Novel sejarah"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create category expected 201, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodPost, "/api/v1/categories", tokenA, `{"nama":"Fiksi Sejarah"}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate category expected 409, got %d", rec.Code)
	}

	// 3. Books (buku) CRUD + search filter
	if rec := doReq(r, http.MethodPost, "/api/v1/books", tokenA, `{"judul":"Bumi Manusia","isbn":"9789799731234","tahun_terbit":1980,"stok":1,"penulis_id":1,"kategori_id":1}`); rec.Code != http.StatusCreated {
		t.Fatalf("create book expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/books?cari=bumi&penulis_id=1&kategori_id=1", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("search books expected 200, got %d", rec.Code)
	}

	// Author cannot be deleted while referenced by a book
	if rec := doReq(r, http.MethodDelete, "/api/v1/authors/1", tokenA, ""); rec.Code != http.StatusConflict {
		t.Fatalf("delete referenced author expected 409, got %d", rec.Code)
	}

	// 4. Borrowings (peminjaman) CRUD + stock decrement/restore + ownership enforcement
	if rec := doReq(r, http.MethodPost, "/api/v1/borrowings", tokenA, `{"buku_id":1,"catatan":"Pinjam 2 minggu"}`); rec.Code != http.StatusCreated {
		t.Fatalf("borrow book expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if store.books[1].Stock != 0 {
		t.Fatalf("expected book stock 0 after borrow, got %d", store.books[1].Stock)
	}

	// Out of stock -> 409
	if rec := doReq(r, http.MethodPost, "/api/v1/borrowings", tokenB, `{"buku_id":1}`); rec.Code != http.StatusConflict {
		t.Fatalf("borrow out-of-stock book expected 409, got %d", rec.Code)
	}

	// Bob cannot view Alice's borrowing -> 403
	if rec := doReq(r, http.MethodGet, "/api/v1/borrowings/1", tokenB, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("other user viewing borrowing expected 403, got %d", rec.Code)
	}

	// Alice returns the book -> stock restored to 1
	if rec := doReq(r, http.MethodPut, "/api/v1/borrowings/1", tokenA, `{"status":"dikembalikan","catatan":"Sudah kembali"}`); rec.Code != http.StatusOK {
		t.Fatalf("return borrowing expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if store.books[1].Stock != 1 {
		t.Fatalf("expected book stock restored to 1, got %d", store.books[1].Stock)
	}

	// Delete borrowing, book, category, author cleanly
	if rec := doReq(r, http.MethodDelete, "/api/v1/borrowings/1", tokenA, ""); rec.Code != http.StatusOK {
		t.Fatalf("delete borrowing expected 200, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodDelete, "/api/v1/books/1", tokenA, ""); rec.Code != http.StatusOK {
		t.Fatalf("delete book expected 200, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodDelete, "/api/v1/categories/1", tokenA, ""); rec.Code != http.StatusOK {
		t.Fatalf("delete category expected 200, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodDelete, "/api/v1/authors/1", tokenA, ""); rec.Code != http.StatusOK {
		t.Fatalf("delete author expected 200, got %d", rec.Code)
	}
}

func TestOpenLibrarySearchLookupAndImport(t *testing.T) {
	r, store := newTestApp()
	token := registerUser(t, r, "Librarian", "lib@example.com")

	if rec := doReq(r, http.MethodGet, "/api/v1/openlibrary/search", "", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty query, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/openlibrary/search?q=golang&limit=5", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for search, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/openlibrary/isbn/9780743273565", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for known ISBN, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/openlibrary/isbn/0000000000", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown ISBN, got %d", rec.Code)
	}

	// Import requires JWT
	if rec := doReq(r, http.MethodPost, "/api/v1/openlibrary/import/9780743273565", "", `{"stok":4}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("import without token expected 401, got %d", rec.Code)
	}

	// Import creates Author, Category, and Book
	rec := doReq(r, http.MethodPost, "/api/v1/openlibrary/import/9780743273565", token, `{"stok":4}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("import expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(store.authors) != 1 || len(store.categories) != 1 || len(store.books) != 1 {
		t.Fatalf("expected 1 author, 1 category, 1 book created; got authors=%d categories=%d books=%d",
			len(store.authors), len(store.categories), len(store.books))
	}
	if store.books[1].PublishedYear != 2004 || store.books[1].Stock != 4 {
		t.Fatalf("unexpected imported book fields: %+v", store.books[1])
	}

	// Duplicate import -> 409
	if rec := doReq(r, http.MethodPost, "/api/v1/openlibrary/import/9780743273565", token, `{"stok":2}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate import expected 409, got %d", rec.Code)
	}
}

func TestCrossrefSearchLookupAndImport(t *testing.T) {
	r, store := newTestApp()
	token := registerUser(t, r, "Researcher", "res@example.com")

	if rec := doReq(r, http.MethodGet, "/api/v1/crossref/search", "", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty query, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/crossref/search?q=software&tipe=book&limit=5", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for crossref search, got %d", rec.Code)
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/crossref/works/10.1007/978-3-319-12345-6", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for known DOI, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(r, http.MethodGet, "/api/v1/crossref/works/10.9999/unknown", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown DOI, got %d", rec.Code)
	}

	// Import requires JWT
	if rec := doReq(r, http.MethodPost, "/api/v1/crossref/import/10.1007/978-3-319-12345-6", "", `{"stok":3}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("crossref import without token expected 401, got %d", rec.Code)
	}

	// Import creates Author, Category, and Book
	rec := doReq(r, http.MethodPost, "/api/v1/crossref/import/10.1007/978-3-319-12345-6", token, `{"stok":3}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("crossref import expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(store.authors) != 1 || len(store.categories) != 1 || len(store.books) != 1 {
		t.Fatalf("expected 1 author, 1 category, 1 book created; got authors=%d categories=%d books=%d",
			len(store.authors), len(store.categories), len(store.books))
	}
	if store.books[1].ISBN != "9783319123456" || store.books[1].PublishedYear != 2022 || store.books[1].Stock != 3 {
		t.Fatalf("unexpected imported crossref book: %+v", store.books[1])
	}

	// Duplicate import -> 409
	if rec := doReq(r, http.MethodPost, "/api/v1/crossref/import/10.1007/978-3-319-12345-6", token, `{"stok":2}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate crossref import expected 409, got %d", rec.Code)
	}
}
