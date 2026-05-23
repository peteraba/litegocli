package specials

import (
	"context"
	"fmt"

	"github.com/peter/litegocli/internal/session"
)

func registerTursoSync(r *Registry) {
	if r.state.DB == nil || !r.state.DB.Backend.SupportsSync() {
		return
	}
	r.register(&Command{
		Name:        ".push",
		Usage:       ".push",
		Description: "Push local changes to the remote Turso database (sync mode only).",
		Handler:     handlePush,
	})
	r.register(&Command{
		Name:        ".pull",
		Usage:       ".pull",
		Description: "Pull remote changes into the local database (sync mode only).",
		Handler:     handlePull,
	})
}

func handlePush(s *session.State, _ []string) error {
	if !s.DB.Backend.SupportsSync() {
		return fmt.Errorf(".push requires --sync mode")
	}
	if err := s.DB.Push(context.Background()); err != nil {
		return err
	}
	fmt.Fprintln(s.Out, "pushed local changes to remote")
	return nil
}

func handlePull(s *session.State, _ []string) error {
	if !s.DB.Backend.SupportsSync() {
		return fmt.Errorf(".pull requires --sync mode")
	}
	changed, err := s.DB.Pull(context.Background())
	if err != nil {
		return err
	}
	if changed {
		s.DB.InvalidateSchema()
		fmt.Fprintln(s.Out, "pulled remote changes")
	} else {
		fmt.Fprintln(s.Out, "already up to date")
	}
	return nil
}
