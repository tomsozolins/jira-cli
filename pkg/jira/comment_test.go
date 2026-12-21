package jira

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func commentServer(t *testing.T, author string, calls *[]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*calls = append(*calls, r.Method+" "+r.URL.Path+" "+string(body))
		switch {
		case r.URL.Path == "/rest/api/2/myself":
			_, _ = w.Write([]byte(`{"name":"me"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/2/issue/TEST-1/comment/10":
			_, _ = w.Write([]byte(`{"id":"10","author":{"name":"` + author + `"},"body":"old"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/rest/api/2/issue/TEST-1/comment/10":
			_, _ = w.Write([]byte(`{"id":"10"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/rest/api/2/issue/TEST-1/comment/10":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestOwnIssueCommentCanBeUpdatedAndDeleted(t *testing.T) {
	var calls []string
	server := commentServer(t, "me", &calls)
	defer server.Close()
	client := NewClient(Config{Server: server.URL}, WithTimeout(3*time.Second))

	_, err := client.CheckOwnIssueComment("TEST-1", "10")
	assert.NoError(t, err)
	assert.NoError(t, client.UpdateIssueComment("TEST-1", "10", "new text"))
	assert.NoError(t, client.DeleteIssueComment("TEST-1", "10"))
	assert.Contains(t, strings.Join(calls, "\n"), `PUT /rest/api/2/issue/TEST-1/comment/10 {"body":"new text`)
	assert.Contains(t, calls, "DELETE /rest/api/2/issue/TEST-1/comment/10 ")
}

func TestIssueCommentOfAnotherUserIsRefused(t *testing.T) {
	var calls []string
	server := commentServer(t, "someone-else", &calls)
	defer server.Close()
	client := NewClient(Config{Server: server.URL}, WithTimeout(3*time.Second))

	_, err := client.CheckOwnIssueComment("TEST-1", "10")
	assert.ErrorContains(t, err, `written by "someone-else"`)
}
