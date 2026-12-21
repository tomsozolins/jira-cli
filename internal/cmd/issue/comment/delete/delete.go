package delete

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/ankitpokhrel/jira-cli/api"
	"github.com/ankitpokhrel/jira-cli/internal/cmdutil"
)

const (
	helpText = `Delete removes a comment that you wrote.`
	examples = `$ jira issue comment delete ISSUE-1 10001`
)

// NewCmdCommentDelete is a comment delete command.
func NewCmdCommentDelete() *cobra.Command {
	return &cobra.Command{
		Use:     "delete ISSUE-KEY COMMENT-ID",
		Short:   "Delete a comment that you wrote",
		Long:    helpText,
		Example: examples,
		Aliases: []string{"remove", "rm"},
		Args:    cobra.ExactArgs(2),
		Run:     deleteComment,
	}
}

func deleteComment(cmd *cobra.Command, args []string) {
	debug, err := cmd.Flags().GetBool("debug")
	cmdutil.ExitIfError(err)

	key := cmdutil.GetJiraIssueKey(viper.GetString("project.key"), args[0])
	id := args[1]

	client := api.DefaultClient(debug)
	_, err = client.CheckOwnIssueComment(key, id)
	cmdutil.ExitIfError(err)

	err = func() error {
		s := cmdutil.Info("Deleting comment")
		defer s.Stop()

		return client.DeleteIssueComment(key, id)
	}()
	cmdutil.ExitIfError(err)

	cmdutil.Success("Comment %s deleted from issue %q", id, key)
	fmt.Printf("%s\n", cmdutil.GenerateServerBrowseURL(viper.GetString("server"), key))
}
