package ide

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	modeJSON    = "json"
	modeSSE     = "sse"
	modeSSEBad  = "ssebad"
	modeHTTP500 = "http500"
	modeGarbage = "garbage"
	modeRPCFail = "rpcfail"
)

type (
	outcome struct {
		code   int
		out    string
		errOut string
	}
)

func fakeIDE(t *testing.T, mode string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var message struct {
			ID     *int   `json:"id"`
			Method string `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if message.ID == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		isInit := message.Method == "initialize"
		w.Header().Set("Mcp-Session-Id", "abc")
		if mode == modeHTTP500 && !isInit {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if mode == modeGarbage && !isInit {
			_, _ = fmt.Fprint(w, "not json at all")
			return
		}
		body := rpcReply(*message.ID, mode, isInit)
		if mode == modeSSE || mode == modeSSEBad {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = fmt.Fprintf(w, "event: message\ndata: %s\n\n", body)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server.URL + "/stream"
}

func rpcReply(id int, mode string, isInit bool) string {
	reply := `{"jsonrpc":"2.0","id":%d,%s}`
	if isInit {
		return fmt.Sprintf(reply, id, `"result":{"protocolVersion":"2025-06-18"}`)
	}
	if mode == modeRPCFail {
		return fmt.Sprintf(reply, id, `"error":{"code":-32602,"message":"file is not in the project"}`)
	}
	inspection := `{"errors":[]}`
	if mode == modeSSEBad {
		inspection = `{"errors":[{"severity":"WARNING","message":"x"}]}`
	}
	return fmt.Sprintf(reply, id, fmt.Sprintf(`"result":{"content":[{"type":"text","text":%q}]}`, inspection))
}

func TestRun_ShouldGradeEveryFileTheIDEInspects(t *testing.T) {
	tests := []struct {
		name     string
		mode     string
		wantExit int
		wantOut  string
		wantErr  string
	}{
		{
			name:     "should pass a clean file when the server answers with JSON",
			mode:     modeJSON,
			wantExit: 0,
			wantOut:  "PASS  a.go\n",
		},
		{
			name:     "should pass a clean file when the server answers with an event stream",
			mode:     modeSSE,
			wantExit: 0,
			wantOut:  "PASS  a.go\n",
		},
		{
			name:     "should fail a file with a problem read from an event stream",
			mode:     modeSSEBad,
			wantExit: 1,
			wantOut:  `FAIL  a.go  [{"severity":"WARNING","message":"x"}]` + "\n",
		},
		{
			name:     "should exit 2 when the server answers with an HTTP error",
			mode:     modeHTTP500,
			wantExit: 2,
			wantErr:  "ERROR a.go  the call failed: IDE server answered HTTP 500",
		},
		{
			name:     "should exit 2 when the body cannot be read",
			mode:     modeGarbage,
			wantExit: 2,
			wantErr:  "ERROR a.go  the IDE response could not be read",
		},
		{
			name:     "should exit 2 when the server answers with a JSON-RPC error",
			mode:     modeRPCFail,
			wantExit: 2,
			wantErr:  "ERROR a.go  file is not in the project",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := execute(t, "--url", fakeIDE(t, tt.mode), "a.go")

			require.Equal(t, tt.wantExit, got.code, got.errOut)
			require.Equal(t, tt.wantOut, got.out)
			require.Contains(t, got.errOut, tt.wantErr)
		})
	}
}

func TestRun_ShouldExitTwoWhenTheServerIsNotReachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL + "/stream"
	server.Close()

	got := execute(t, "--url", url, "a.go")

	require.Equal(t, 2, got.code)
	require.Contains(t, got.errOut, "is its MCP server enabled?")
}

func TestRun_ShouldExitTwoWhenAFileIsMissing(t *testing.T) {
	got := execute(t, "--url", "http://127.0.0.1:1/stream")

	require.Equal(t, 2, got.code)
	require.Contains(t, got.errOut, "Usage: go-gates ide")
}

func execute(t *testing.T, args ...string) outcome {
	t.Helper()
	var out, errOut bytes.Buffer

	code := Run(t.Context(), slices.Concat([]string{"--project", "/project"}, args), Env{
		Stdout: &out,
		Stderr: &errOut,
	})

	return outcome{
		code:   code,
		out:    out.String(),
		errOut: errOut.String(),
	}
}
