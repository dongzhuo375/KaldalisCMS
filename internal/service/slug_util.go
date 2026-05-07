package service

import (
	"KaldalisCMS/internal/core"
	"context"
	"fmt"
)

// slugExistsFn is the minimal contract a repository must satisfy to participate
// in unique-slug generation: report whether a candidate slug already exists.
type slugExistsFn func(ctx context.Context, slug string) (bool, error)

// generateUniqueSlug returns the first non-conflicting slug, falling back to
// "<initial>-1", "<initial>-2"... up to maxAttempts. Domain is used in error
// messages and op tags so failures stay attributable.
func generateUniqueSlug(ctx context.Context, exists slugExistsFn, domain, initial string) (string, error) {
	const maxAttempts = 100

	current := initial
	counter := 0
	for {
		taken, err := exists(ctx, current)
		if err != nil {
			return "", normalizeServiceErrorWithOpMsg(domain+".generate_unique_slug", "check slug uniqueness failed", err)
		}
		if !taken {
			return current, nil
		}

		counter++
		if counter >= maxAttempts {
			return "", fmt.Errorf("%w: unable to generate unique slug for %s within max attempts", core.ErrConflict, domain)
		}
		current = fmt.Sprintf("%s-%d", initial, counter)
	}
}
