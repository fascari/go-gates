package hook

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	keepFor = 30 * 24 * time.Hour
)

type (
	// store remembers the trees that passed, for every session, and the blocks of one session.
	store struct {
		passes  string
		journal string
	}

	// block with no tree marks a pass, which ends the blocks in a row before it.
	block struct {
		Tree      string `json:"tree"`
		Remaining string `json:"remaining"`
	}
)

func openStore(session, root string) (store, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return store{}, fmt.Errorf("finding the cache directory: %w", err)
	}
	dir := filepath.Join(cache, "go-gates", "hook")
	opened := store{
		passes:  filepath.Join(dir, "passes"),
		journal: filepath.Join(dir, "sessions", nameOf(session, root)),
	}
	for _, path := range []string{opened.passes, filepath.Dir(opened.journal)} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			return store{}, fmt.Errorf("creating the hook cache: %w", err)
		}
		dropOld(path)
	}
	return opened, nil
}

func nameOf(session, root string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%q %q", session, root))
	return hex.EncodeToString(sum[:])
}

func dropOld(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err == nil && time.Since(info.ModTime()) > keepFor {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
}

func (s store) hasPassed(tree string) bool {
	_, err := os.Stat(filepath.Join(s.passes, tree))
	return err == nil
}

func (s store) recordPass(tree string) error {
	if err := os.WriteFile(filepath.Join(s.passes, tree), nil, 0o600); err != nil {
		return fmt.Errorf("remembering the pass: %w", err)
	}
	return s.endRow()
}

func (s store) endRow() error {
	row, err := s.blocks()
	if err != nil || len(row) == 0 {
		return err
	}
	return s.record(block{})
}

// record appends one line in one write, so two hooks at once never lose each other's.
func (s store) record(latest block) error {
	line, err := json.Marshal(latest)
	if err != nil {
		return fmt.Errorf("encoding the block: %w", err)
	}
	file, err := os.OpenFile(s.journal, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("remembering the block: %w", err)
	}
	_, err = file.Write(append(line, '\n'))
	return errors.Join(err, file.Close())
}

// blocks returns the blocks in a row since the last pass, one per tree.
func (s store) blocks() ([]block, error) {
	text, err := os.ReadFile(s.journal)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the blocks of the session: %w", err)
	}
	var row []block
	lines := bytes.SplitSeq(bytes.TrimSpace(text), []byte("\n"))
	for line := range lines {
		var entry block
		switch err := json.Unmarshal(line, &entry); {
		case err != nil:
		case entry.Tree == "":
			row = nil
		case len(row) == 0 || row[len(row)-1].Tree != entry.Tree:
			row = append(row, entry)
		default:
		}
	}
	return row, nil
}
