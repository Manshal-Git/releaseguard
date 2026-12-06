package snapshot

import (
	"context"
	"fmt"
	"io/fs"
	"os/exec"
	"strings"
)

type Git struct {
	Commit string
}

func Resolve(ctx context.Context, revision string) (Git, error) {
	if strings.TrimSpace(revision) == "" {
		return Git{}, fmt.Errorf("revision must be non-empty")
	}
	output, err := runGit(ctx, "rev-parse", "--verify", "--end-of-options", revision+"^{commit}")
	if err != nil {
		return Git{}, fmt.Errorf("resolve revision %q to a local commit: %w", revision, err)
	}
	return Git{Commit: strings.TrimSpace(string(output))}, nil
}

func (snapshot Git) ReadFile(ctx context.Context, path string) ([]byte, error) {
	output, err := runGit(ctx, "ls-tree", "--full-tree", "-z", snapshot.Commit, "--", path)
	if err != nil {
		return nil, &ObjectError{snapshot.Commit, path, err}
	}
	if len(output) == 0 {
		return nil, fs.ErrNotExist
	}

	header, entry, ok := strings.Cut(string(output), "\t")
	fields := strings.Fields(header)
	if !ok || entry != path+"\x00" || len(fields) != 3 {
		return nil, &ObjectError{snapshot.Commit, path, fmt.Errorf("unexpected git ls-tree output")}
	}
	if fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755") {
		return nil, fmt.Errorf("manifest is not a regular file")
	}

	data, err := runGit(ctx, "cat-file", "blob", fields[2])
	if err != nil {
		return nil, &ObjectError{snapshot.Commit, path, fmt.Errorf("read blob %s: %w", fields[2], err)}
	}
	return data, nil
}

type ObjectError struct {
	Commit string
	Path   string
	Err    error
}

func (err *ObjectError) Error() string {
	return fmt.Sprintf("read %q at commit %s from local Git objects: %v", err.Path, err.Commit, err.Err)
}

func (err *ObjectError) Unwrap() error {
	return err.Err
}

func runGit(ctx context.Context, args ...string) ([]byte, error) {
	options := []string{"--no-lazy-fetch", "--no-replace-objects", "--no-optional-locks", "--literal-pathspecs"}
	command := exec.CommandContext(ctx, "git", append(options, args...)...)
	output, err := command.Output()
	if failure, ok := err.(*exec.ExitError); ok && len(failure.Stderr) > 0 {
		return nil, fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(failure.Stderr)))
	}
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return output, nil
}
