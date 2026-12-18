package ide

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	errUnreadable = errors.New("the IDE response could not be read")
)

type (
	rpcMessage struct {
		ID     json.RawMessage `json:"id"`
		Result *rpcResult      `json:"result"`
		Error  *rpcError       `json:"error"`
	}

	rpcResult struct {
		IsError bool         `json:"isError"`
		Content []rpcContent `json:"content"`
	}

	rpcContent struct {
		Text string `json:"text"`
	}

	rpcError struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
)

func (e rpcError) Error() string {
	var details []string
	if e.Code != 0 {
		details = append(details, "code "+strconv.Itoa(e.Code))
	}
	hasData := len(e.Data) > 0 && string(e.Data) != "null"
	if hasData {
		details = append(details, "data "+string(e.Data))
	}
	if len(details) == 0 {
		return e.Message
	}
	return fmt.Sprintf("%s (%s)", e.Message, strings.Join(details, ", "))
}

func findMessage(body []byte, id int) (rpcMessage, error) {
	messages, err := readMessages(body)
	if err != nil {
		return rpcMessage{}, err
	}
	want := strconv.Itoa(id)
	for _, m := range messages {
		if string(m.ID) == want {
			return m, nil
		}
	}
	return rpcMessage{}, fmt.Errorf("%w: no reply to call %d", errUnreadable, id)
}

func readMessages(body []byte) ([]rpcMessage, error) {
	trimmed := bytes.TrimSpace(body)
	if bytes.HasPrefix(trimmed, []byte("[")) {
		var messages []rpcMessage
		return messages, unreadable(json.Unmarshal(trimmed, &messages))
	}
	if bytes.HasPrefix(trimmed, []byte("{")) {
		var message rpcMessage
		err := json.Unmarshal(trimmed, &message)
		return []rpcMessage{message}, unreadable(err)
	}
	return readEvents(string(body))
}

func readEvents(text string) ([]rpcMessage, error) {
	var messages []rpcMessage
	var data []string
	flush := func() error {
		if len(data) == 0 {
			return nil
		}
		var message rpcMessage
		err := json.Unmarshal([]byte(strings.Join(data, "\n")), &message)
		data = nil
		messages = append(messages, message)
		return unreadable(err)
	}
	lines := strings.Lines(text)
	for line := range lines {
		line = strings.TrimRight(line, "\r\n")
		payload, isData := strings.CutPrefix(line, "data:")
		if isData {
			data = append(data, strings.TrimLeft(payload, " "))
			continue
		}
		if line == "" {
			if err := flush(); err != nil {
				return nil, err
			}
		}
	}
	return messages, flush()
}

func unreadable(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", errUnreadable, err)
}
