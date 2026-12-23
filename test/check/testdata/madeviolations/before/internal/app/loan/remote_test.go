//go:build integration

package loan

import (
	"net/http"
	"testing"
)

func TestRemote_ShouldAnswer(t *testing.T) {
	response, err := http.Get("https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
}
