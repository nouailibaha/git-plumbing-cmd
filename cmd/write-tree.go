package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	gitobject "github.com/nouailib/git-plumbing-cmd/internal/git-object"
	gitrepo "github.com/nouailib/git-plumbing-cmd/internal/git-repo"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(writeTreeCmd)
}

var writeTreeCmd = &cobra.Command{
	Use:   "write-tree",
	Short: "Creates a tree object using the current index. The name of the new tree object is printed to standard output.",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := os.Getwd()
		if err != nil {
			return err
		}

		treeSha, err := runWriteTree(dir)
		if err != nil {
			return err
		}

		fmt.Printf("%s\n", treeSha)
		return nil
	},
}

func runWriteTree(dir string) (string, error) {
	items, _ := os.ReadDir(dir)
	entries := []gitobject.TreeEntry{}

	for _, v := range items {
		var entry gitobject.TreeEntry

		if strings.Contains(v.Name(), ".git") {
			continue
		}

		if !v.IsDir() {
			f, err := os.Open(filepath.Join(dir, v.Name()))
			if err != nil {
				return "", err
			}

			sha, err := gitrepo.InsertObjectAndGetSha(f, "blob", true)
			if err != nil {
				return "", err
			}

			entry = gitobject.TreeEntry{
				Name: v.Name(),
				Mode: string(gitobject.TreeModeFromFileMode(v.Type())),
				SHA:  sha,
				Type: gitobject.Blob,
			}

		} else {
			sha, err := runWriteTree(filepath.Join(dir, v.Name()))
			if err != nil {
				return "", err
			}

			entry = gitobject.TreeEntry{
				Name: v.Name(),
				Mode: string(gitobject.TreeModeFromFileMode(v.Type())),
				Type: gitobject.Tree,
				SHA:  sha,
			}
		}

		entries = append(entries, entry)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})

	return createTreeFile(&entries)
}

func createTreeFile(entries *[]gitobject.TreeEntry) (string, error) {
	tmpF, err := gitrepo.CreateTempFile("_temp_tree")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmpF.Name())

	f, err := gitobject.CreateTempTreeFile(tmpF, *entries)
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())

	treeSha, err := gitrepo.InsertObjectAndGetSha(f, string(gitobject.Tree), true)
	if err != nil {
		return "", err
	}
	return treeSha, nil
}
