package router

import (
	"net/http"
	"time"

	"library-api/internal/handler"
	"library-api/internal/middleware"
	jwtpkg "library-api/pkg/jwt"
	"library-api/pkg/response"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type Handlers struct {
	Health      *handler.HealthHandler
	Auth        *handler.AuthHandler
	Author      *handler.AuthorHandler
	Category    *handler.CategoryHandler
	Book        *handler.BookHandler
	Borrowing   *handler.BorrowingHandler
	OpenLibrary *handler.OpenLibraryHandler
	Crossref    *handler.CrossrefHandler
}

func New(h Handlers, jwtManager *jwtpkg.Manager) http.Handler {
	r := chi.NewRouter()

	// Core middlewares
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Custom JSON 404 / 405 handlers
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "endpoint tidak ditemukan")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusMethodNotAllowed, "metode HTTP tidak diizinkan")
	})

	// Health check
	r.Get("/health", h.Health.Check)

	authMW := middleware.Auth(jwtManager)

	r.Route("/api/v1", func(api chi.Router) {
		// Authentication
		api.Route("/auth", func(ar chi.Router) {
			ar.Post("/register", h.Auth.Register)
			ar.Post("/login", h.Auth.Login)

			ar.Group(func(protected chi.Router) {
				protected.Use(authMW)
				protected.Get("/me", h.Auth.Me)
			})
		})

		// Authors
		api.Route("/authors", func(ar chi.Router) {
			ar.Get("/", h.Author.List)
			ar.Get("/{id}", h.Author.GetByID)

			ar.Group(func(protected chi.Router) {
				protected.Use(authMW)
				// Optional: restrict mutations to admin using middleware.RequireRole(model.RoleAdmin)
				protected.Post("/", h.Author.Create)
				protected.Put("/{id}", h.Author.Update)
				protected.Delete("/{id}", h.Author.Delete)
			})
		})

		// Categories
		api.Route("/categories", func(cr chi.Router) {
			cr.Get("/", h.Category.List)
			cr.Get("/{id}", h.Category.GetByID)

			cr.Group(func(protected chi.Router) {
				protected.Use(authMW)
				protected.Post("/", h.Category.Create)
				protected.Put("/{id}", h.Category.Update)
				protected.Delete("/{id}", h.Category.Delete)
			})
		})

		// Books
		api.Route("/books", func(br chi.Router) {
			br.Get("/", h.Book.List)
			br.Get("/{id}", h.Book.GetByID)

			br.Group(func(protected chi.Router) {
				protected.Use(authMW)
				protected.Post("/", h.Book.Create)
				protected.Put("/{id}", h.Book.Update)
				protected.Delete("/{id}", h.Book.Delete)
			})
		})

		// Borrowings (all endpoints require authentication)
		api.Route("/borrowings", func(br chi.Router) {
			br.Use(authMW)
			br.Get("/", h.Borrowing.List)
			br.Get("/{id}", h.Borrowing.GetByID)
			br.Post("/", h.Borrowing.Create)
			br.Put("/{id}", h.Borrowing.Update)
			br.Delete("/{id}", h.Borrowing.Delete)
		})

		// Open Library Public API integration
		if h.OpenLibrary != nil {
			api.Route("/openlibrary", func(ol chi.Router) {
				ol.Get("/search", h.OpenLibrary.Search)
				ol.Get("/isbn/{isbn}", h.OpenLibrary.GetByISBN)

				ol.Group(func(protected chi.Router) {
					protected.Use(authMW)
					protected.Post("/import/{isbn}", h.OpenLibrary.ImportByISBN)
				})
			})
		}

		// Crossref Public API integration
		if h.Crossref != nil {
			api.Route("/crossref", func(cr chi.Router) {
				cr.Get("/search", h.Crossref.Search)
				cr.Get("/works/*", h.Crossref.GetByDOI)

				cr.Group(func(protected chi.Router) {
					protected.Use(authMW)
					protected.Post("/import/*", h.Crossref.ImportByDOI)
				})
			})
		}
	})

	return r
}
