package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/models"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"gorm.io/gorm"
)

// ContentService encapsulates business logic for Content operations.
// It coordinates repositories within GORM transactions and dispatches async work via goroutines.
type ContentService struct {
	contentRepo repositories.ContentRepository
	db          *gorm.DB
	mu          sync.Mutex // guards async worker group if needed
}

// NewContentService creates a ContentService with the given repository and DB.
func NewContentService(contentRepo repositories.ContentRepository, db *gorm.DB) *ContentService {
	return &ContentService{contentRepo: contentRepo, db: db}
}

// txContentRepo returns a transaction-scoped content repository bound to tx.
func (s *ContentService) txContentRepo(tx *gorm.DB) repositories.ContentRepository {
	return repository.NewGormContentRepository(tx)
}

// CreateContentResult holds the outcome of a content creation.
type CreateContentResult struct {
	ContentID  int64
	Categories []int64
	Genres     []int64
}

// CreateContent creates a content record together with its category and genre links
// inside a single GORM transaction. If any step fails, everything is rolled back.
// Async analytics/notification events are dispatched via goroutines (non-blocking).
func (s *ContentService) CreateContent(ctx context.Context, c *models.Content, categoryIDs, genreIDs []int64) (*CreateContentResult, error) {
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("begin transaction: %w", tx.Error)
	}

	// Ensure rollback on panic or early return
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	txRepo := s.txContentRepo(tx)

	// 1. Create the content record
	if _, err := txRepo.Create(ctx, c); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("create content: %w", err)
	}

	// 2. Assign categories within the same transaction
	if err := txRepo.AssignCategories(ctx, c.ID, categoryIDs); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("assign categories: %w", err)
	}

	// 3. Assign genres within the same transaction
	if err := txRepo.AssignGenres(ctx, c.ID, genreIDs); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("assign genres: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	result := &CreateContentResult{
		ContentID:  c.ID,
		Categories: categoryIDs,
		Genres:     genreIDs,
	}

	// 4. Fire-and-forget async analytics event via goroutine (multithreaded background work)
	// This does not block the HTTP response. Recover + bounded context so a
	// panic or slow downstream call cannot crash the process during long runs.
	go func() {
		defer func() { _ = recover() }()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		s.emitContentCreatedEvent(ctx, c.ID, c.Title, categoryIDs, genreIDs)
	}()

	return result, nil
}

// emitContentCreatedEvent is an async background task running in a goroutine.
// It simulates pushing analytics/notification events without blocking the HTTP layer.
func (s *ContentService) emitContentCreatedEvent(ctx context.Context, contentID int64, title string, categoryIDs, genreIDs []int64) {
	_ = ctx
	_ = contentID
	_ = title
	_ = categoryIDs
	_ = genreIDs
	// In production: push to Kafka/Redis, call analytics service, notify subscribers.
}

// UpdateContent updates a content record and its taxonomy links transactionally.
func (s *ContentService) UpdateContent(ctx context.Context, c *models.Content, categoryIDs, genreIDs []int64) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("begin transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	txRepo := s.txContentRepo(tx)

	if err := txRepo.Update(ctx, c); err != nil {
		tx.Rollback()
		return fmt.Errorf("update content: %w", err)
	}
	if err := txRepo.AssignCategories(ctx, c.ID, categoryIDs); err != nil {
		tx.Rollback()
		return fmt.Errorf("assign categories: %w", err)
	}
	if err := txRepo.AssignGenres(ctx, c.ID, genreIDs); err != nil {
		tx.Rollback()
		return fmt.Errorf("assign genres: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	go func() {
		defer func() { _ = recover() }()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		s.emitContentUpdatedEvent(ctx, c.ID)
	}()
	return nil
}

// emitContentUpdatedEvent is an async goroutine task for content update events.
func (s *ContentService) emitContentUpdatedEvent(ctx context.Context, contentID int64) {
	_ = ctx
	_ = contentID
}

// GetContent fetches a single content by ID (read-only, no transaction).
func (s *ContentService) GetContent(ctx context.Context, id int64) (*models.Content, error) {
	return s.contentRepo.GetByID(ctx, id)
}

// GetContentBySlug fetches a single content by slug (read-only).
func (s *ContentService) GetContentBySlug(ctx context.Context, slug string) (*models.Content, error) {
	return s.contentRepo.GetBySlug(ctx, slug)
}

// ListContent returns paginated contents with filters (read-only).
func (s *ContentService) ListContent(ctx context.Context, opts repositories.ListContentOpts) ([]*models.Content, int64, error) {
	return s.contentRepo.List(ctx, opts)
}

// DeleteContent removes a content and its taxonomy links atomically.
func (s *ContentService) DeleteContent(ctx context.Context, id int64) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("begin transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	txRepo := s.txContentRepo(tx)

	if err := txRepo.AssignCategories(ctx, id, nil); err != nil {
		tx.Rollback()
		return fmt.Errorf("clear categories: %w", err)
	}
	if err := txRepo.AssignGenres(ctx, id, nil); err != nil {
		tx.Rollback()
		return fmt.Errorf("clear genres: %w", err)
	}
	if err := txRepo.Delete(ctx, id); err != nil {
		tx.Rollback()
		return fmt.Errorf("delete content: %w", err)
	}

	return tx.Commit().Error
}

// IncrementViewCount atomically increments view count (goroutine-safe via DB atomic update).
func (s *ContentService) IncrementViewCount(ctx context.Context, id int64) error {
	return s.contentRepo.IncrementViewCount(ctx, id)
}

var _ = sync.WaitGroup{}
