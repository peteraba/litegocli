package db

// Backend identifies which database driver backs a connection.
type Backend string

const (
	BackendSQLite    Backend = "sqlite"
	BackendLibSQL    Backend = "libsql"
	BackendTursoSync Backend = "turso-sync"
)

// SupportsSync reports whether Push/Pull are available for this backend.
func (b Backend) SupportsSync() bool {
	return b == BackendTursoSync
}
