package cmd

import (
	"fmt"

	gitobject "github.com/nouailib/git-plumbing-cmd/internal/git-object"
	gitrepo "github.com/nouailib/git-plumbing-cmd/internal/git-repo"
	"github.com/spf13/cobra"
)

type TFlag string

const (
	objType    TFlag = "type"
	objSize    TFlag = "size"
	objContent TFlag = "pretty-print"
)

func init() {
	catFileCmd.Flags().StringP(string(objContent), "p", "", "pretty-print object's content.")
	catFileCmd.Flags().StringP(string(objType), "t", "", "show object type.")
	catFileCmd.Flags().StringP(string(objSize), "s", "", "show object size.")

	catFileCmd.MarkFlagsOneRequired(string(objContent), string(objType), string(objSize))
	rootCmd.AddCommand(catFileCmd)
}

var catFileCmd = &cobra.Command{
	Use:   "cat-file",
	Short: "Display the contents/metadata of git objects in a human-readable form.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return catFileRun(cmd)
	}}

func catFileRun(cmd *cobra.Command) error {
	sha, flag := getSha1BasedOnPassedFlag(cmd)

	objectData, err := gitrepo.GetObjectData(sha)
	if err != nil {
		return err
	}

	gitObject, error := gitobject.GetGitObject(objectData)
	if error != nil {
		return error
	}

	printObject(gitObject, flag)
	return nil
}

func printObject(obj *gitobject.GitObject, flag TFlag) {
	switch flag {
	case objContent:
		fmt.Print(obj.GetContent())
	case objType:
		fmt.Printf("%s\n", obj.GetType())
	case objSize:
		fmt.Printf("%s\n", obj.GetSize())
	default:
		panic("unreachable")
	}
}

func getSha1BasedOnPassedFlag(cmd *cobra.Command) (string, TFlag) {
	flags := []TFlag{objContent, objSize, objType}

	for _, v := range flags {
		if cmd.Flags().Changed(string(v)) {
			value, _ := cmd.Flags().GetString(string(v))
			return value, v
		}
	}

	return "", ""
}
