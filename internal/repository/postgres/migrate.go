package postgres

import (
	"context"
	"fmt"
	"os"
	"strings"
)

func (s *Store) MigrateFile(ctx context.Context, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", path, err)
	}
	for _, statement := range strings.Split(string(data), "-- statement") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := s.pool.Exec(ctx, statement); err != nil {
			return fmt.Errorf("execute migration: %w", err)
		}
	}
	return nil
}
