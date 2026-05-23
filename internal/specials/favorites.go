package specials

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/peter/litegocli/internal/config"
)

// FavoriteStore is a thin wrapper around the [favorite_queries] section in the
// config file. It persists changes back to disk so favourites survive across
// sessions.
type FavoriteStore struct {
	mu  sync.Mutex
	cfg *config.Config
}

// NewFavoriteStore wraps the favourites in `cfg`.
func NewFavoriteStore(cfg *config.Config) *FavoriteStore {
	if cfg.Favorites == nil {
		cfg.Favorites = map[string]string{}
	}
	return &FavoriteStore{cfg: cfg}
}

// Get returns the saved SQL for `name`, plus a found flag.
func (f *FavoriteStore) Get(name string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	q, ok := f.cfg.Favorites[name]
	return q, ok
}

// Names returns the list of saved query names in sorted order.
func (f *FavoriteStore) Names() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0, len(f.cfg.Favorites))
	for k := range f.cfg.Favorites {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Save persists `query` under `name`. The config file is rewritten so the
// favourite survives a restart.
func (f *FavoriteStore) Save(name, query string) error {
	f.mu.Lock()
	f.cfg.Favorites[name] = query
	f.mu.Unlock()
	return f.cfg.Save()
}

// Delete removes the named favourite. Missing entries are silently ignored.
func (f *FavoriteStore) Delete(name string) error {
	f.mu.Lock()
	delete(f.cfg.Favorites, name)
	f.mu.Unlock()
	return f.cfg.Save()
}

// Substitute replaces positional placeholders ($1, $2, ...) with `args`.
// Missing arguments are replaced with an empty string but reported via the
// returned error.
func Substitute(query string, args []string) (string, error) {
	re := regexp.MustCompile(`\$(\d+)`)
	var missing []string
	out := re.ReplaceAllStringFunc(query, func(token string) string {
		idx := 0
		_, _ = fmt.Sscanf(token, "$%d", &idx)
		if idx <= 0 || idx > len(args) {
			missing = append(missing, token)
			return ""
		}
		return args[idx-1]
	})
	if len(missing) > 0 {
		return out, fmt.Errorf("missing argument(s): %s", strings.Join(missing, " "))
	}
	return out, nil
}
