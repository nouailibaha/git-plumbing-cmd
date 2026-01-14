package gitrepo

import (
	"compress/zlib"
	"crypto/sha1"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
)

func InitRepo() {
	for _, dir := range []string{".git", ".git/objects", ".git/refs"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating directory: %s\n", err)
		}
	}

	headFileContents := []byte("ref: refs/heads/master\n")
	if err := os.WriteFile(".git/HEAD", headFileContents, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %s\n", err)
	}

	fmt.Println("Initialized git directory")
}

func InsertObjectAndGetSha(f *os.File, objType string, createF bool) (string, error) {
	hash := sha1.New()

	finfo, err := f.Stat()
	if err != nil {
		return "", err
	}

	header := fmt.Sprintf("%s %d\x00", objType, finfo.Size())
	hash.Write([]byte(header))

	teeReader := io.TeeReader(f, hash)
	if createF {
		return addFileToGitObjects(teeReader, header, hash)
	}

	_, cpErr := io.Copy(io.Discard, teeReader)
	if cpErr != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func GetObjectData(sha string) ([]byte, error) {
	inputFile, err := SearchAndOpenFile(sha)
	if err != nil {
		return nil, err
	}
	defer inputFile.Close()

	decompressedObj, error := DecompressObject(inputFile)
	if error != nil {
		return nil, error
	}

	return decompressedObj, nil
}

func DecompressObject(inputFile *os.File) ([]byte, error) {
	reader, err := zlib.NewReader(inputFile)
	if err != nil {
		return nil, fmt.Errorf("Error while decompressing using ZLIB %v", err)
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("Error while reading the decompressed stream %v", err)
	}
	return decompressed, nil
}

func SearchAndOpenFile(fileSha string) (*os.File, error) {
	path, err := FindDirUp(".git")
	if err != nil {
		return nil, fmt.Errorf("fatal: not a git repository (or any of the parent directories): .git\n")
	}

	dirName := fileSha[:2]
	fileName := fileSha[2:]

	f, err := os.Open(fmt.Sprintf("%s/objects/%s/%s", path, dirName, fileName))
	if err != nil {
		return nil, fmt.Errorf("fatal: Not a valid object name %s%s\n", dirName, fileName)
	}

	return f, nil
}

func FindDirUp(target string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	current := wd
	for {
		candidate := filepath.Join(current, target)

		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return candidate, nil
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}

		current = parent
	}

	return "", errors.New("directory not found")
}

func CreateTempFile(prefix string) (*os.File, error) {
	gitDir, err := FindDirUp(".git")
	if err != nil {
		return nil, err
	}

	f, err := os.CreateTemp(fmt.Sprintf("%s/objects/", gitDir), prefix)
	if err != nil {
		return nil, err
	}

	return f, nil
}

// private
func addFileToGitObjects(teeReader io.Reader, header string, hash hash.Hash) (string, error) {
	path, err := FindDirUp(".git")
	if err != nil {
		return "", err
	}

	tmp, err := CreateTempFile("_tmp_obj")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())

	// zlib compression
	zlw := zlib.NewWriter(tmp)
	defer zlw.Close()

	if _, err := zlw.Write([]byte(header)); err != nil {
		return "", err
	}
	if _, err := io.Copy(zlw, teeReader); err != nil {
		return "", err
	}

	// sha1 calc
	sha1 := fmt.Sprintf("%x", hash.Sum(nil))

	dirName := sha1[:2]
	fileName := sha1[2:]

	dirPath := fmt.Sprintf("%s/objects/%s", path, dirName)
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return "", err
	}

	filePath := fmt.Sprintf("%s/%s", dirPath, fileName)
	newF, ferr := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if ferr != nil {
		return "", ferr
	}
	defer newF.Close()

	// insertion of file
	renameErr := os.Rename(tmp.Name(), filePath)
	if renameErr != nil {
		return "", renameErr
	}

	return sha1, nil
}
