// Package session defines the long-lived state shared between the REPL, the
// specials registry and the output renderer. Pulling it into its own package
// keeps the dependency graph acyclic: `repl` and `specials` both import
// `session` but not each other.
package session

import (
	"io"

	"github.com/peter/litegocli/internal/config"
	"github.com/peter/litegocli/internal/db"
	"github.com/peter/litegocli/internal/logging"
	"github.com/peter/litegocli/internal/output"
)

// SpecialsHandler is the contract the REPL needs from a specials registry. It
// is defined here instead of in the specials package so session can refer to it
// without creating an import cycle.
type SpecialsHandler interface {
	// Handle is given the entire input line. It returns (true, nil) when the
	// line was a special command (whether or not the command succeeded), or
	// (false, nil) when the caller should treat the line as SQL.
	Handle(stmt string) (handled bool, err error)
}

// State carries every dependency the REPL and specials need access to. The
// pointer values let specials mutate things like the renderer's format
// (`\T fancy`) or the pager state (`pager`/`nopager`) and have those changes
// take effect immediately on subsequent queries.
type State struct {
	DB       *db.Conn
	Config   *config.Config
	Logger   *logging.Logger
	Out      io.Writer
	Err      io.Writer
	Renderer *output.Renderer
	Specials SpecialsHandler

	// Exit is set to true by the `\q`, `.quit`, etc. specials. The REPL
	// inspects it after each command.
	Exit bool

	// PrefillBuffer is consumed by the REPL on the next iteration to pre-fill
	// the input line. The schema browser uses this to send a chosen
	// `SELECT * FROM x` statement back to the prompt.
	PrefillBuffer string
}
