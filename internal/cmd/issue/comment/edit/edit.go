package edit

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/ankitpokhrel/jira-cli/api"
	"github.com/ankitpokhrel/jira-cli/internal/cmdutil"
)

const (
	helpText = `Edit replaces the body of a comment that you wrote.`
	examples = `$ jira issue comment edit ISSUE-1 10001 "New comment body"

# Load the new body from a file, or from standard input with -
$ jira issue comment edit ISSUE-1 10001 --template -`
)

// NewCmdCommentEdit is a comment edit command.
func NewCmdCommentEdit() *cobra.Command {
	cmd := cobra.Command{
		Use:     "edit ISSUE-KEY COMMENT-ID [COMMENT_BODY]",
		Short:   "Edit a comment that you wrote",
		Long:    helpText,
		Example: examples,
		Aliases: []string{"update"},
		Args:    cobra.RangeArgs(2, 3),
		Run:     edit,
	}

	cmd.Flags().StringP("template", "T", "", "Path to a file to read the comment body from, - for standard input")

	return &cmd
}

func edit(cmd *cobra.Command, args []string) {
	debug, err := cmd.Flags().GetBool("debug")
	cmdutil.ExitIfError(err)
	template, err := cmd.Flags().GetString("template")
	cmdutil.ExitIfError(err)

	key := cmdutil.GetJiraIssueKey(viper.GetString("project.key"), args[0])
	id := args[1]

	var body string
	switch {
	case len(args) == 3:
		body = args[2]
	case template != "":
		b, err := cmdutil.ReadFile(template)
		cmdutil.ExitIfError(err)
		body = string(b)
	}
	if body == "" {
		cmdutil.Failed("The comment body is empty")
	}

	client := api.DefaultClient(debug)
	_, err = client.CheckOwnIssueComment(key, id)
	cmdutil.ExitIfError(err)

	err = func() error {
		s := cmdutil.Info("Updating comment")
		defer s.Stop()

		return client.UpdateIssueComment(key, id, body)
	}()
	cmdutil.ExitIfError(err)

	cmdutil.Success("Comment %s updated in issue %q", id, key)
	fmt.Printf("%s\n", cmdutil.GenerateServerBrowseURL(viper.GetString("server"), key))
}
