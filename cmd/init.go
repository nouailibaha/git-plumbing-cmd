package cmd

import (
	gitrepo "github.com/nouailib/git-plumbing-cmd/internal/git-repo"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a git repo",
	Run: func(cmd *cobra.Command, args []string) {
		gitrepo.InitRepo()
	},
}
