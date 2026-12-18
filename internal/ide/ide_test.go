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
	cleanInspection = `{"errors":[]}`
	warnInspection  = `{"errors":[{"severity":"WARNING","message":"x"}]}`
)

type (
	toolCall struct {
		id   int
		file string
	}

	toolHandler func(w http.ResponseWriter, call toolCall)

	outcome struct {
		code   int
		out    string
		errOut string
	}
)

func fakeIDE(t *testing.T, tool toolHandler) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var message struct {
			ID     *int   `json:"id"`
			Method string `json:"method"`
			Params struct {
				Arguments struct {
					FilePath string `json:"filePath"`
				} `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if message.ID == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Mcp-Session-Id", "abc")
		if message.Method == "initialize" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, reply(*message.ID, `"result":{"protocolVersion":"2025-06-18"}`))
			return
		}
		tool(w, toolCall{
			id:   *message.ID,
			file: message.Params.Arguments.FilePath,
		})
	}))
	t.Cleanup(server.Close)
	return server.URL + "/stream"
}

func reply(id int, body string) string {
	return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,%s}`, id, body)
}

func inspectionResult(inspection string) string {
	return fmt.Sprintf(`"result":{"content":[{"type":"text","text":%q}]}`, inspection)
}

func answerJSON(inspection string) toolHandler {
	return func(w http.ResponseWriter, call toolCall) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, reply(call.id, inspectionResult(inspection)))
	}
}

func answerEvents(inspection string) toolHandler {
	return func(w http.ResponseWriter, call toolCall) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, "event: message\ndata: %s\n\n", reply(call.id, inspectionResult(inspection)))
	}
}

func answerRPCError(body string) toolHandler {
	return func(w http.ResponseWriter, call toolCall) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, reply(call.id, `"error":`+body))
	}
}

func answerStatus(status int) toolHandler {
	return func(w http.ResponseWriter, _ toolCall) {
		w.WriteHeader(status)
	}
}

func answerBody(body string) toolHandler {
	return func(w http.ResponseWriter, _ toolCall) {
		_, _ = fmt.Fprint(w, body)
	}
}

func answerTruncated(w http.ResponseWriter, _ toolCall) {
	w.Header().Set("Content-Length", "500")
	_, _ = fmt.Fprint(w, `{"jsonrpc":"2.0"`)
}

func answerPerFile(byFile map[string]string) toolHandler {
	return func(w http.ResponseWriter, call toolCall) {
		answerJSON(byFile[call.file])(w, call)
	}
}

func TestRun_ShouldPrintTheVerdictOfTheFile(t *testing.T) {
	tests := []struct {
		name     string
		tool     toolHandler
		wantExit int
		wantOut  string
	}{
		{
			name:     "should pass a clean file when the server answers with JSON",
			tool:     answerJSON(cleanInspection),
			wantExit: 0,
			wantOut:  "PASS  a.go\n",
		},
		{
			name:     "should pass a clean file when the server answers with an event stream",
			tool:     answerEvents(cleanInspection),
			wantExit: 0,
			wantOut:  "PASS  a.go\n",
		},
		{
			name:     "should fail a file with a problem read from an event stream",
			tool:     answerEvents(warnInspection),
			wantExit: 1,
			wantOut:  `FAIL  a.go  [{"severity":"WARNING","message":"x"}]` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := execute(t, "--url", fakeIDE(t, tt.tool), "a.go")

			require.Equal(t, tt.wantExit, got.code, got.errOut)
			require.Equal(t, tt.wantOut, got.out)
			require.Empty(t, got.errOut)
		})
	}
}

func TestRun_ShouldKeepGoingAfterAFileFails(t *testing.T) {
	tool := answerPerFile(map[string]string{
		"bad.go":  warnInspection,
		"good.go": cleanInspection,
	})

	got := execute(t, "--url", fakeIDE(t, tool), "bad.go", "good.go")

	require.Equal(t, 1, got.code, got.errOut)
	require.Equal(t, `FAIL  bad.go  [{"severity":"WARNING","message":"x"}]`+"\nPASS  good.go\n", got.out)
}

func TestRun_ShouldExitTwoWhenTheIDEAnswerIsUnusable(t *testing.T) {
	tests := []struct {
		name    string
		tool    toolHandler
		wantErr string
	}{
		{
			name:    "should name the operation and the status when the server answers with an HTTP error",
			tool:    answerStatus(http.StatusInternalServerError),
			wantErr: "ERROR a.go  get_file_problems a.go: IDE server answered HTTP 500",
		},
		{
			name:    "should say the reply is missing when the body holds no message",
			tool:    answerBody("not json at all"),
			wantErr: "ERROR a.go  the IDE response could not be read: no reply to call 2\n",
		},
		{
			name:    "should keep the JSON error when the body is not valid JSON",
			tool:    answerBody(`{"jsonrpc":"2.0",`),
			wantErr: "ERROR a.go  the IDE response could not be read: unexpected end of JSON input\n",
		},
		{
			name:    "should keep the I/O error when the body is cut short",
			tool:    answerTruncated,
			wantErr: "ERROR a.go  get_file_problems a.go: the IDE response could not be read: unexpected EOF\n",
		},
		{
			name:    "should print the message alone when the JSON-RPC error has no code or data",
			tool:    answerRPCError(`{"message":"file is not in the project"}`),
			wantErr: "ERROR a.go  file is not in the project\n",
		},
		{
			name:    "should print the code and the data when the JSON-RPC error has them",
			tool:    answerRPCError(`{"code":-32602,"message":"file is not in the project","data":{"path":"a.go"}}`),
			wantErr: `ERROR a.go  file is not in the project (code -32602, data {"path":"a.go"})` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := execute(t, "--url", fakeIDE(t, tt.tool), "a.go")

			require.Equal(t, 2, got.code, got.errOut)
			require.Empty(t, got.out)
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
