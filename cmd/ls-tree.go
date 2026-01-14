package cmd

import (
	"fmt"

	gitobject "github.com/nouailib/git-plumbing-cmd/internal/git-object"
	gitrepo "github.com/nouailib/git-plumbing-cmd/internal/git-repo"
	"github.com/spf13/cobra"
)

const nameOnlyFlag = "name-only"

func init() {
	rootCmd.AddCommand(lsTreeCmd)

	lsTreeCmd.Flags().String(nameOnlyFlag, "", "List only filenames (instead of the long output), one per line")
}

var lsTreeCmd = &cobra.Command{
	Use:   "ls-tree",
	Short: "Lists the contents of a given tree object, like what '/bin/ls -a' does in the current working directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		sha, err := getSha1BasedOnPassedFlagLsTree(cmd, args)
		if err != nil {
			return err
		}

		objectData, err := gitrepo.GetObjectData(sha)
		if err != nil {
			return err
		}

		giObject, err := gitobject.GetGitObject(objectData)
		if err != nil {
			return err
		}

		if !giObject.IsTree() {
			return fmt.Errorf("Invalid object type.")
		}

		flag := cmd.Flags().Changed(nameOnlyFlag)
		result := giObject.GetTreeContent(flag)

		fmt.Print(result)
		return nil
	},
}

func getSha1BasedOnPassedFlagLsTree(cmd *cobra.Command, args []string) (string, error) {
	if cmd.Flags().Changed(nameOnlyFlag) {
		v, _ := cmd.Flags().GetString(nameOnlyFlag)
		return v, nil
	}

	if len(args) > 0 {
		return args[0], nil
	}

	return "", fmt.Errorf("Object wasnt defined")
}
