package platform

import (
	"context"
	"sync"

	"github.com/wyw14/cry-077/internal/domain"
)

type LocalSearchIndexer struct {
	mu      sync.RWMutex
	entries map[domain.ID]*domain.Glyph
}

func NewLocalSearchIndexer() *LocalSearchIndexer {
	return &LocalSearchIndexer{entries: make(map[domain.ID]*domain.Glyph)}
}

func (i *LocalSearchIndexer) IndexGlyph(ctx context.Context, glyph *domain.Glyph) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	i.entries[glyph.ID] = glyph.Clone()
	return nil
}

func (i *LocalSearchIndexer) RemoveGlyph(ctx context.Context, glyphID domain.ID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.entries, glyphID)
	return nil
}

func (i *LocalSearchIndexer) Count() int { i.mu.RLock(); defer i.mu.RUnlock(); return len(i.entries) }
