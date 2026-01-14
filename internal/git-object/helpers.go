package gitobject

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"
)

type TreeMode string

const (
	TreeModeDir  TreeMode = "40000"
	TreeModeFile TreeMode = "100644"
	TreeModeExec TreeMode = "100755"
)

func TreeModeFromFileMode(m fs.FileMode) TreeMode {
	switch {
	case m.IsDir():
		return TreeModeDir
	case m.IsRegular() && m&0111 != 0:
		return TreeModeExec
	case m.IsRegular():
		return TreeModeFile
	default:
		return "000000"
	}
}

func CreateTempTreeFile(tmpF *os.File, treeContent []TreeEntry) (*os.File, error) {
	writer := bufio.NewWriter(tmpF)
	for _, v := range treeContent {
		shaBytes, err := hex.DecodeString(v.SHA)
		if err != nil {
			return nil, err
		}

		writer.WriteString(fmt.Sprintf("%s %s\x00", v.Mode, v.Name))
		writer.Write(shaBytes)
	}
	writer.Flush()

	_, seekErr := tmpF.Seek(0, io.SeekStart)
	if seekErr != nil {
		return nil, seekErr
	}

	return tmpF, nil
}

func CreateTempCommitFile(tmpF *os.File, commit CommitEntry) (*os.File, error) {
	now := time.Now().UTC()

	timestamp := now.Unix()
	tz, _ := now.Zone()

	authorEntry := fmt.Sprintf("%s <%s> %v %s", commit.Author.Name, commit.Author.Email, timestamp, tz)
	commiterEntry := fmt.Sprintf("%s <%s> %v %s", commit.Committer.Name, commit.Committer.Email, timestamp, tz)

	entry := fmt.Sprintf("tree %s\nparent %s\nauthor %s\ncommiter %s\n\n%s\n", commit.TreeSha, commit.Parent, authorEntry, commiterEntry, commit.Message)

	tmpF.WriteString(entry)

	_, seekErr := tmpF.Seek(0, io.SeekStart)
	if seekErr != nil {
		return nil, seekErr
	}

	return tmpF, nil
}
