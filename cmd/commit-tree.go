package cmd

import (
	"fmt"
	"os"

	gitobject "github.com/nouailib/git-plumbing-cmd/internal/git-object"
	gitrepo "github.com/nouailib/git-plumbing-cmd/internal/git-repo"
	"github.com/spf13/cobra"
)

const (
	messageFlag = "message"
	parentFlag  = "parent"
)

func init() {
	commitTree.Flags().StringP(messageFlag, "m", "", "commit message")
	commitTree.Flags().StringP(parentFlag, "p", "", "parent commit sha")

	commitTree.MarkFlagRequired(messageFlag)

	rootCmd.AddCommand(commitTree)
}

var commitTree = &cobra.Command{
	Use:   "commit-tree",
	Short: "Creates a new commit object based on the provided tree object and emits the new commit object id on stdout",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("Tree SHA wasn't provided")
		}

		treeSha := args[0]

		parentSha, _ := cmd.Flags().GetString(parentFlag)
		message, _ := cmd.Flags().GetString(messageFlag)

		commitEntry := gitobject.CommitEntry{
			TreeSha: treeSha,
			Author: gitobject.Contributor{
				Name:  "Jhon",
				Email: "jhon.doe@gmail.com",
			},
			Committer: gitobject.Contributor{
				Name:  "Jhon",
				Email: "jhon.doe@gmail.com",
			},
			Message: message,
			Parent:  parentSha,
		}

		tmpF, err := gitrepo.CreateTempFile("_temp_commit")
		if err != nil {
			return err
		}
		defer os.Remove(tmpF.Name())

		commitF, err := gitobject.CreateTempCommitFile(tmpF, commitEntry)
		if err != nil {
			return err
		}
		defer os.Remove(commitF.Name())

		commitSha, err := gitrepo.InsertObjectAndGetSha(commitF, string(gitobject.Commit), true)
		if err != nil {
			return err
		}

		fmt.Println(commitSha)
		return nil
	},
}
