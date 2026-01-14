package cmd

import (
	"fmt"
	"os"

	gitrepo "github.com/nouailib/git-plumbing-cmd/internal/git-repo"
	"github.com/spf13/cobra"
)

const (
	typeFlag  = "type"
	writeFlag = "write"
)

func init() {
	hashObjectCmd.Flags().StringP(typeFlag, "t", "blob", "Specify the type of object to be created (default: 'blob'). Possible values are commit, tree, blob, and tag.")
	hashObjectCmd.Flags().StringP(writeFlag, "w", "", "Actually write the object into the object database.")

	rootCmd.AddCommand(hashObjectCmd)
}

var hashObjectCmd = &cobra.Command{
	Use:   "hash-object",
	Short: "Display the contents/metadata of git objects in a human-readable form.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return hashObjectRun(cmd, args)
	},
}

func hashObjectRun(cmd *cobra.Command, args []string) error {
	objectT, _ := cmd.Flags().GetString(typeFlag)

	filePath := getFilePath(cmd, args)
	if filePath == "" {
		os.Exit(0)
	}

	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	createF := cmd.Flags().Changed(string(writeFlag))
	sha1, err := gitrepo.InsertObjectAndGetSha(f, objectT, createF)
	if err != nil {
		return err
	}

	fmt.Println(sha1)
	return nil
}

func getFilePath(cmd *cobra.Command, args []string) string {
	filePArg := getFilePathFromArgs(args)
	filePFlag, _ := cmd.Flags().GetString(writeFlag)

	if filePArg != "" {
		return filePArg
	} else if filePFlag != "" {
		return filePFlag
	} else {
		return ""
	}
}

func getFilePathFromArgs(args []string) string {
	if len(args) > 0 {
		return args[0]
	}

	return ""
}
