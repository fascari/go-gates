package hook

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/fascari/go-gates/internal/gates"
)

const (
	// An agent harness ends a hook itself after some minutes, and then nobody learns that nothing was checked.
	defaultTimeout = 5 * time.Minute

	maxBlocks    = 3
	maxInputSize = 1 << 20
)

var (
	//go:embed usage.txt
	usage string

	errTimeout = errors.New("the time limit of the hook ran out")
)

type (
	Env struct {
		Assets gates.Assets
		Stdin  io.Reader
		Stdout io.Writer
	}

	// event is what the harness writes on stdin. A field it leaves out keeps its zero value.
	event struct {
		SessionID      string `json:"session_id"`
		Cwd            string `json:"cwd"`
		StopHookActive *bool  `json:"stop_hook_active"`
	}
)

// Run always returns 0, because a harness reads any other code as its own kind of answer.
func Run(ctx context.Context, args []string, env Env) int {
	given, err := parseTimeout(args)
	if errors.Is(err, flag.ErrHelp) {
		_, _ = fmt.Fprint(env.Stdout, usage)
		return 0
	}
	reply := notVerified(err)
	if err == nil {
		reply = answerWithin(ctx, given, env)
	}
	if reply != (answer{}) {
		encoder := json.NewEncoder(env.Stdout)
		encoder.SetEscapeHTML(false)
		_ = encoder.Encode(reply)
	}
	return 0
}

func parseTimeout(args []string) (time.Duration, error) {
	flags := flag.NewFlagSet("go-gates hook", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	timeout := flags.Duration("timeout", defaultTimeout, "")
	if err := flags.Parse(args); err != nil {
		return 0, err
	}
	if flags.NArg() > 0 {
		return 0, fmt.Errorf("unknown argument: %s", flags.Arg(0))
	}
	return *timeout, nil
}

func answerWithin(ctx context.Context, timeout time.Duration, env Env) (reply answer) {
	defer func() {
		if r := recover(); r != nil {
			reply = notVerified(fmt.Errorf("internal error: %v", r))
		}
	}()
	ctx, cancel := context.WithTimeoutCause(ctx, timeout, errTimeout)
	defer cancel()
	reply, err := decide(ctx, receive(ctx, env.Stdin), env.Assets)
	switch {
	case ctx.Err() != nil:
		return notVerified(context.Cause(ctx))
	case err != nil:
		return notVerified(err)
	default:
		return reply
	}
}

// receive gives up with ctx, since a harness that never closes stdin would hang the hook.
func receive(ctx context.Context, stdin io.Reader) event {
	received := make(chan event, 1)
	go func() {
		var in event
		defer func() {
			if recover() != nil {
				in = event{}
			}
			received <- in
		}()
		in = readEvent(stdin)
	}()
	select {
	case in := <-received:
		return in
	case <-ctx.Done():
		return event{}
	}
}

func readEvent(stdin io.Reader) event {
	var in event
	text, err := io.ReadAll(io.LimitReader(stdin, maxInputSize))
	if err != nil || json.Unmarshal(text, &in) != nil {
		return event{}
	}
	return in
}

func decide(ctx context.Context, in event, assets gates.Assets) (answer, error) {
	root, found, err := moduleRoot(in.Cwd)
	if err != nil || !found {
		return answer{}, err
	}
	project, hasWork, err := gates.Open(ctx, root, assets)
	if err != nil || !hasWork {
		return answer{}, err
	}
	store, err := openStore(in.SessionID, project.Root())
	if err != nil {
		return answer{}, err
	}
	// Sessions with no id share one record, and only this field tells where a new one starts.
	if in.SessionID == "" && in.StopHookActive != nil && !*in.StopHookActive {
		if err := store.startOver(); err != nil {
			return answer{}, err
		}
	}
	return judge(ctx, project, store)
}

func judge(ctx context.Context, project gates.Project, store store) (answer, error) {
	tree, err := project.Fingerprint(ctx)
	if err != nil {
		return answer{}, err
	}
	if given, passed := store.passOf(tree); passed {
		return advise(store, given), store.endRow()
	}
	blocks, err := store.blocks()
	if err != nil {
		return answer{}, err
	}
	if last := len(blocks) - 1; last >= 0 && blocks[last].Tree == tree {
		return released(blocks[last].Remaining), nil
	}
	verdict, err := project.Check(ctx)
	switch {
	case err != nil || ctx.Err() != nil:
		return answer{}, err
	case len(verdict.Failures) > 0:
		return blockOrRelease(store, len(blocks), block{
			Tree:      tree,
			Remaining: remaining(verdict),
		}), nil
	case len(verdict.Unchecked) > 0:
		return notVerified(uncheckedError(verdict)), nil
	default:
		given := adviceOn(verdict)
		return advise(store, given), recordUnlessMoved(ctx, project, store, pass{
			Tree:   tree,
			Advice: given,
		})
	}
}

// advise tells the user about the same findings once in a session.
func advise(store store, given advice) answer {
	if store.lastAdvice() == given.Set {
		return answer{}
	}
	// Saying it twice is better than never, so a failure to remember it changes nothing.
	_ = store.recordAdvice(given.Set)
	if given.Set == "" {
		return answer{}
	}
	return adviseUser(given)
}

// A block nobody remembers could repeat forever, so a failure to record it releases the agent too.
func blockOrRelease(store store, earlier int, latest block) answer {
	err := store.record(latest)
	if err != nil || earlier >= maxBlocks {
		return released(latest.Remaining)
	}
	return blocked(latest.Remaining)
}

// An editor may save a file while the gates run, and then the pass belongs to neither tree.
func recordUnlessMoved(ctx context.Context, project gates.Project, store store, passed pass) error {
	now, err := project.Fingerprint(ctx)
	if err != nil || now != passed.Tree {
		return err
	}
	return store.recordPass(passed)
}

func moduleRoot(cwd string) (string, bool, error) {
	if info, err := os.Stat(cwd); err != nil || !info.IsDir() {
		cwd = "."
	}
	dir, err := filepath.Abs(cwd)
	if err != nil {
		return "", false, fmt.Errorf("finding the working directory: %w", err)
	}
	for {
		_, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil {
			return dir, true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", false, fmt.Errorf("looking for go.mod: %w", err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false, nil
		}
		dir = parent
	}
}
