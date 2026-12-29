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
	store struct {
		passes  string
		journal string
	}

	block struct {
		Tree      string `json:"tree"`
		Remaining string `json:"remaining"`
	}

	pass struct {
		Tree   string
		Advice advice
	}

	entry struct {
		block
		Advised *string `json:"advised,omitempty"`
	}
)

func openStore(session, root string) (store, error) {
	passes, err := cacheDir("passes")
	if err != nil {
		return store{}, err
	}
	sessions, err := cacheDir("sessions")
	if err != nil {
		return store{}, err
	}
	return store{
		passes:  passes,
		journal: filepath.Join(sessions, nameOf(session, root)),
	}, nil
}

func cacheDir(name string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("finding the cache directory: %w", err)
	}
	dir := filepath.Join(cache, "go-gates", "hook", name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("creating the hook cache: %w", err)
	}
	dropOld(dir)
	return dir, nil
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
