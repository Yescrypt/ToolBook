// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"context"
	"crypto/sha1" //nolint:gosec // git's own object id, not a security hash
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sort"
	"unicode/utf8"
)

// treeBatchBytes caps one create-tree request; bigger change sets chain
// several trees (each based on the previous) so no request gets huge.
const treeBatchBytes = 3 << 20

// blobSHA is git's object id for content, so unchanged files can be skipped
// by comparing against a listed tree without downloading anything.
func blobSHA(content []byte) string {
	h := sha1.New() //nolint:gosec
	_, _ = fmt.Fprintf(h, "blob %d\x00", len(content))
	_, _ = h.Write(content)
	return hex.EncodeToString(h.Sum(nil))
}

// commitChanges writes put (path → content) and removes del on top of
// parent in one commit, using only the REST API — no local git needed.
// Text files ride inline in the tree request; binary ones (icons) go up as
// blobs first. Returns the new commit's sha; the caller moves the branch.
func commitChanges(ctx context.Context, gh *githubClient, owner, repo, parent string,
	put map[string][]byte, del []string, msg string) (string, error) {
	baseTree, err := gh.commitTree(ctx, owner, repo, parent)
	if err != nil {
		return "", err
	}
	paths := make([]string, 0, len(put))
	for p := range put {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var batch []map[string]any
	size := 0
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		t, err := gh.createTree(ctx, owner, repo, baseTree, batch)
		if err != nil {
			return err
		}
		baseTree, batch, size = t, nil, 0
		return nil
	}
	for _, p := range paths {
		content := put[p]
		e := map[string]any{"path": p, "mode": "100644", "type": "blob"}
		if utf8.Valid(content) {
			e["content"] = string(content)
		} else {
			sha, err := gh.createBlob(ctx, owner, repo, base64.StdEncoding.EncodeToString(content))
			if err != nil {
				return "", err
			}
			e["sha"] = sha
		}
		if size+len(content) > treeBatchBytes {
			if err := flush(); err != nil {
				return "", err
			}
		}
		batch = append(batch, e)
		size += len(content)
	}
	for _, p := range del {
		batch = append(batch, map[string]any{"path": p, "mode": "100644", "type": "blob", "sha": nil})
	}
	if err := flush(); err != nil {
		return "", err
	}
	return gh.createCommit(ctx, owner, repo, msg, baseTree, parent)
}
