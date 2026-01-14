package gitobject

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

type GitObjectType string

var (
	Blob   GitObjectType = "blob"
	Tree   GitObjectType = "tree"
	Commit GitObjectType = "commit"
)

type GitObject struct {
	gType   GitObjectType
	size    string
	content []byte
}

type TreeEntry struct {
	Mode string
	Type GitObjectType
	Name string
	SHA  string
}

type CommitEntry struct {
	TreeSha   string
	Parent    string
	Author    Contributor
	Committer Contributor
	Message   string
}

type Contributor struct {
	Name  string
	Email string
}

func GetGitObject(decompressedObj []byte) (*GitObject, error) {
	g := &GitObject{}

	parsingErr := g.parseObject(decompressedObj)
	if parsingErr != nil {
		return nil, parsingErr
	}

	return g, nil
}

func (g *GitObject) IsTree() bool {
	return g.gType == Tree
}

func (g *GitObject) IsBlob() bool {
	return g.gType == Blob
}

func (g *GitObject) IsCommit() bool {
	return g.gType == Commit
}

func (g *GitObject) GetType() string {
	return string(g.gType)
}

func (g *GitObject) GetSize() string {
	return g.size
}

func (g *GitObject) GetContent() string {
	switch g.gType {
	case Blob:
		return string(g.content)
	case Commit:
		return string(g.content)
	case Tree:
		return g.GetTreeContent(false)
	default:
		return ""
	}
}

func (g *GitObject) GetTreeContent(nameOnly bool) string {
	result := g.parseTreeObject(g.content, &[]TreeEntry{})
	var final strings.Builder

	for _, v := range result {
		var entry string
		if !nameOnly {
			entry = fmt.Sprintf("%s %s %s    %s\n", v.Mode, v.Type, v.SHA, v.Name)
		} else {
			entry = fmt.Sprintf("%s\n", v.Name)
		}

		final.WriteString(entry)
	}

	return final.String()
}

func (g *GitObject) parseObject(raw []byte) error {
	nullIdx := bytes.IndexByte(raw, 0)
	if nullIdx == -1 {
		return errors.New("Invalid git object")
	}

	header := string(raw[:nullIdx])
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 {
		return errors.New("invalid git object header")
	}

	gitObjectSize := parts[1]
	gitObjectType := GitObjectType(parts[0])

	g.size = gitObjectSize
	g.gType = gitObjectType
	g.content = raw[nullIdx+1:]

	return nil
}

func (g *GitObject) parseTreeObject(raw []byte, result *[]TreeEntry) []TreeEntry {
	if len(raw) == 0 {
		return nil
	}

	nullIdx := bytes.IndexByte(raw, 0)

	modeAndName := string(raw[:nullIdx])
	parts := strings.SplitN(modeAndName, " ", 2)

	mode := parts[0]
	if len(mode) < 6 {
		mode = fmt.Sprintf("%06s", mode)
	}

	var gitObject GitObjectType
	if mode == "040000" {
		gitObject = Tree
	} else {
		gitObject = Blob
	}

	fileName := parts[1]
	sha1 := hex.EncodeToString(raw[nullIdx+1 : nullIdx+21])

	*result = append(*result, TreeEntry{
		Mode: mode,
		Type: gitObject,
		Name: fileName,
		SHA:  sha1,
	})
	g.parseTreeObject(raw[nullIdx+21:], result)

	return *result
}
