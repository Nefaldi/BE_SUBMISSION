package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"library-api/internal/config"
	"library-api/internal/database"
	"library-api/internal/handler"
	"library-api/internal/repository"
	"library-api/internal/router"
	"library-api/internal/service"
	"library-api/pkg/crossref"
	jwtpkg "library-api/pkg/jwt"
	"library-api/pkg/openlibrary"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := database.NewMySQL(cfg.DB, cfg.App.Env)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}

	if cfg.DB.AutoMigrate {
		if err := database.AutoMigrate(db); err != nil {
			log.Fatalf("migration error: %v", err)
		}
		log.Println("database auto-migration completed")
	}

	jwtManager := jwtpkg.NewManager(cfg.JWT.Secret, cfg.JWT.ExpiresIn)
	olClient := openlibrary.NewClient(
		cfg.OpenLibrary.BaseURL,
		cfg.OpenLibrary.UserAgent,
		cfg.OpenLibrary.Timeout,
	)
	crClient := crossref.NewClient(
		cfg.Crossref.BaseURL,
		cfg.Crossref.Mailto,
		cfg.Crossref.UserAgent,
		cfg.Crossref.Timeout,
	)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	authorRepo := repository.NewAuthorRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	bookRepo := repository.NewBookRepository(db)
	borrowingRepo := repository.NewBorrowingRepository(db)

	// Services
	authService := service.NewAuthService(userRepo, jwtManager)
	authorService := service.NewAuthorService(authorRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	bookService := service.NewBookService(bookRepo, authorRepo, categoryRepo)
	borrowingService := service.NewBorrowingService(borrowingRepo, bookRepo)
	openLibraryService := service.NewOpenLibraryService(olClient, bookRepo, authorRepo, categoryRepo)
	crossrefService := service.NewCrossrefService(crClient, bookRepo, authorRepo, categoryRepo)

	// Handlers
	handlers := router.Handlers{
		Health: handler.NewHealthHandler(func(ctx context.Context) error {
			sqlDB, err := db.DB()
			if err != nil {
				return err
			}
			return sqlDB.PingContext(ctx)
		}),
		Auth:        handler.NewAuthHandler(authService),
		Author:      handler.NewAuthorHandler(authorService),
		Category:    handler.NewCategoryHandler(categoryService),
		Book:        handler.NewBookHandler(bookService),
		Borrowing:   handler.NewBorrowingHandler(borrowingService),
		OpenLibrary: handler.NewOpenLibraryHandler(openLibraryService),
		Crossref:    handler.NewCrossrefHandler(crossrefService),
	}

	srv := &http.Server{
		Addr:              ":" + cfg.App.Port,
		Handler:           router.New(handlers, jwtManager),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("server running on http://localhost:%s (env=%s)", cfg.App.Port, cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped")
}
