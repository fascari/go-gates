package hook

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/fascari/go-gates/internal/gitdiff"
)

// A resumed or forked session may have edited code before, so a start taken then would excuse that work.
func (e event) beginsSession() bool {
	return e.SessionID != "" && slices.Contains([]string{"startup", "clear"}, e.Source)
}

// The first start wins, because a cleared session may keep its id and the work it did before.
func rememberStart(session string, start gitdiff.Snapshot) error {
	path, err := startPath(session, start.Top)
	if err != nil {
		return err
	}
	text, err := json.Marshal(start)
	if err != nil {
		return fmt.Errorf("encoding the start of the session: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) //nolint:gosec // G304: a hash in its own cache
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("remembering the start of the session: %w", err)
	}
	_, err = file.Write(text)
	return errors.Join(err, file.Close())
}

func startOf(session, top string) (gitdiff.Snapshot, bool) {
	path, err := startPath(session, top)
	if err != nil {
		return gitdiff.Snapshot{}, false
	}
	text, err := os.ReadFile(path) //nolint:gosec // G304: a hash in its own cache
	var start gitdiff.Snapshot
	if err != nil || json.Unmarshal(text, &start) != nil {
		return gitdiff.Snapshot{}, false
	}
	return start, true
}

func startPath(session, top string) (string, error) {
	dir, err := cacheDir("starts")
	return filepath.Join(dir, nameOf(session, top)), err
}
