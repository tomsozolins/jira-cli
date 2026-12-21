package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ankitpokhrel/jira-cli/pkg/md"
)

// IssueComment is one comment from GET /issue/{key}/comment/{id}.
type IssueComment struct {
	ID     string `json:"id"`
	Author struct {
		Name string `json:"name"`
	} `json:"author"`
	Body string `json:"body"`
}

// GetIssueComment fetches one comment of an issue.
func (c *Client) GetIssueComment(key, id string) (*IssueComment, error) {
	res, err := c.GetV2(context.Background(), fmt.Sprintf("/issue/%s/comment/%s", key, id), nil)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, ErrEmptyResponse
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, formatUnexpectedResponse(res)
	}

	var comment IssueComment
	err = json.NewDecoder(res.Body).Decode(&comment)

	return &comment, err
}

// UpdateIssueComment replaces the body of a comment.
func (c *Client) UpdateIssueComment(key, id, comment string) error {
	body, err := json.Marshal(map[string]string{"body": md.ToJiraMD(comment)})
	if err != nil {
		return err
	}

	res, err := c.PutV2(context.Background(), fmt.Sprintf("/issue/%s/comment/%s", key, id), body, Header{
		"Accept":       "application/json",
		"Content-Type": "application/json",
	})
	if err != nil {
		return err
	}
	if res == nil {
		return ErrEmptyResponse
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return formatUnexpectedResponse(res)
	}
	return nil
}

// DeleteIssueComment removes a comment from an issue.
func (c *Client) DeleteIssueComment(key, id string) error {
	res, err := c.DeleteV2(context.Background(), fmt.Sprintf("/issue/%s/comment/%s", key, id), nil)
	if err != nil {
		return err
	}
	if res == nil {
		return ErrEmptyResponse
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusNoContent {
		return formatUnexpectedResponse(res)
	}
	return nil
}

// CheckOwnIssueComment returns the comment if the current user wrote it.
func (c *Client) CheckOwnIssueComment(key, id string) (*IssueComment, error) {
	me, err := c.Me()
	if err != nil {
		return nil, err
	}
	comment, err := c.GetIssueComment(key, id)
	if err != nil {
		return nil, err
	}
	if comment.Author.Name != me.Login {
		return nil, fmt.Errorf("comment %s on %s was written by %q, not by you (%q)", id, key, comment.Author.Name, me.Login)
	}
	return comment, nil
}
