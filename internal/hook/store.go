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

	pass struct {
		Tree   string
		Advice advice
	}

	// entry is a line of the journal: a block, or the set of findings the user was last told about.
	entry struct {
		block
		Advised *string `json:"advised,omitempty"`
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

func nameOf(parts ...string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%q", parts))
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

// passOf returns what every session should tell its user about a tree that passed.
func (s store) passOf(tree string) (advice, bool) {
	text, err := os.ReadFile(filepath.Join(s.passes, tree))
	var given advice
	if err != nil || json.Unmarshal(text, &given) != nil {
		return advice{}, false
	}
	return given, true
}

func (s store) recordPass(passed pass) error {
	text, err := json.Marshal(passed.Advice)
	if err != nil {
		return fmt.Errorf("encoding the pass: %w", err)
	}
	if err := os.WriteFile(filepath.Join(s.passes, passed.Tree), text, 0o600); err != nil {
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

// startOver forgets the blocks and the advice of a session with no id that ended.
func (s store) startOver() error {
	if s.lastAdvice() != "" {
		if err := s.recordAdvice(""); err != nil {
			return err
		}
	}
	return s.endRow()
}

func (s store) record(latest block) error {
	return s.add(entry{
		block: latest,
	})
}

func (s store) recordAdvice(set string) error {
	return s.add(entry{
		Advised: &set,
	})
}

// add appends one line in one write, so two hooks at once never lose each other's.
func (s store) add(latest entry) error {
	line, err := json.Marshal(latest)
	if err != nil {
		return fmt.Errorf("encoding the journal of the session: %w", err)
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
	entries, err := s.entries()
	var row []block
	for _, e := range entries {
		switch {
		case e.Advised != nil:
		case e.Tree == "":
			row = nil
		case len(row) == 0 || row[len(row)-1].Tree != e.Tree:
			row = append(row, e.block)
		default:
		}
	}
	return row, err
}

// lastAdvice returns nothing when the user was told nothing since the last clean pass.
func (s store) lastAdvice() string {
	entries, err := s.entries()
	if err != nil {
		return ""
	}
	last := ""
	for _, e := range entries {
		if e.Advised != nil {
			last = *e.Advised
		}
	}
	return last
}

func (s store) entries() ([]entry, error) {
	text, err := os.ReadFile(s.journal)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the journal of the session: %w", err)
	}
	var found []entry
	lines := bytes.SplitSeq(bytes.TrimSpace(text), []byte("\n"))
	for line := range lines {
		var e entry
		if json.Unmarshal(line, &e) == nil {
			found = append(found, e)
		}
	}
	return found, nil
}
