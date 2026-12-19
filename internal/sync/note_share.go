// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package sync

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/store"
)

const noteBranchPrefix = "toolbook-note-"

var (
	ErrNotePreviewChanged = errors.New("note or destination changed; review the preview again")
	ErrNoteShareBusy      = errors.New("a note publication is already in progress")
	ErrNoteShareBase      = errors.New("choose a base branch outside the note and book sharing namespaces")
	githubLoginSegment    = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

func contributionBranch(branch string) bool {
	name := strings.ToLower(branch)
	return strings.HasPrefix(name, noteBranchPrefix) || strings.HasPrefix(name, bookBranchPrefix)
}

// NoteSharePreview is exactly what the note share action will publish.
type NoteSharePreview struct {
	Markdown string `json:"markdown"`
	Upstream string `json:"upstream"`
	Base     string `json:"base"`
	Revision string `json:"revision"`
}

type NoteShareResult struct {
	PRURL            string `json:"pr_url,omitempty"`
	AlreadyPublished bool   `json:"already_published"`
}

// PreviewNoteShare prepares one saved note locally and does not contact GitHub.
func (svc *Service) PreviewNoteShare(ctx context.Context, id int64) (NoteSharePreview, error) {
	note, err := svc.st.GetNote(ctx, id)
	if err != nil {
		return NoteSharePreview{}, err
	}
	settings, err := svc.st.GetSyncSettings(ctx)
	if err != nil {
		return NoteSharePreview{}, err
	}
	return notePreview(note, settings), nil
}

func notePreview(note store.NoteRow, settings store.SyncSettings) NoteSharePreview {
	title := strings.Join(strings.Fields(note.Title), " ")
	markdown := "# " + title + "\n\n" + strings.TrimRight(note.Body, "\r\n") + "\n"
	base := settings.Base
	if base == "" {
		base = "main"
	}
	revision := sha256.Sum256([]byte(settings.Upstream + "\x00" + base + "\x00" + markdown))
	return NoteSharePreview{Markdown: markdown, Upstream: settings.Upstream, Base: base, Revision: fmt.Sprintf("%x", revision)}
}

// ShareNote matches the approved preview before using the stored GitHub token.
func (svc *Service) ShareNote(ctx context.Context, id int64, revision string) (NoteShareResult, error) {
	svc.mu.Lock()
	if svc.sharingNote {
		svc.mu.Unlock()
		return NoteShareResult{}, ErrNoteShareBusy
	}
	svc.sharingNote = true
	svc.mu.Unlock()
	defer func() {
		svc.mu.Lock()
		svc.sharingNote = false
		svc.mu.Unlock()
	}()

	preview, err := svc.PreviewNoteShare(ctx, id)
	if err != nil {
		return NoteShareResult{}, err
	}
	if preview.Revision != revision {
		return NoteShareResult{}, ErrNotePreviewChanged
	}
	token, err := GetToken(ctx)
	if err != nil {
		return NoteShareResult{}, err
	}
	return publishNote(ctx, newGithubClient(svc.apiBase, token), preview)
}

func publishNote(ctx context.Context, gh *githubClient, note NoteSharePreview) (NoteShareResult, error) {
	if contributionBranch(note.Base) {
		return NoteShareResult{}, ErrNoteShareBase
	}
	upOwner, upRepo, err := splitOwnerRepo(note.Upstream)
	if err != nil {
		return NoteShareResult{}, err
	}
	owner, repo, err := shareHeadRepo(ctx, gh, upOwner, upRepo, note.Base)
	if err != nil {
		return NoteShareResult{}, err
	}
	if !githubLoginSegment.MatchString(owner) {
		return NoteShareResult{}, fmt.Errorf("GitHub returned an invalid account name")
	}
	branch := noteBranchPrefix + note.Revision
	openPR, err := gh.findOpenPR(ctx, upOwner, upRepo, owner, branch, note.Base)
	if err != nil {
		return NoteShareResult{}, err
	}
	if openPR != nil {
		return NoteShareResult{PRURL: openPR.HTMLURL}, nil
	}

	parent, err := gh.refSHA(ctx, upOwner, upRepo, note.Base)
	if err != nil {
		return NoteShareResult{}, err
	}
	rootTree, err := gh.commitTree(ctx, upOwner, upRepo, parent)
	if err != nil {
		return NoteShareResult{}, err
	}
	content := []byte(note.Markdown)
	dir := path.Join("docs/community-notes", strings.ToLower(owner))
	filename := path.Join(dir, note.Revision+".md")
	existing := map[string]string{}
	if err := listDir(ctx, gh, upOwner, upRepo, rootTree, dir, existing); err != nil {
		return NoteShareResult{}, err
	}
	if existing[filename] == blobSHA(content) {
		return NoteShareResult{AlreadyPublished: true}, nil
	}
	if existing[filename] != "" {
		return NoteShareResult{}, fmt.Errorf("the note path already holds different content")
	}

	_, err = gh.refSHA(ctx, owner, repo, branch)
	switch {
	case errors.Is(err, errNotFound):
		parent, err := shareParent(ctx, gh, upOwner, upRepo, owner, repo, note.Base)
		if err != nil {
			return NoteShareResult{}, err
		}
		sha, err := commitChanges(ctx, gh, owner, repo, parent, map[string][]byte{filename: content}, nil, "docs: contribute a ToolBook note")
		if err != nil {
			return NoteShareResult{}, err
		}
		if err := gh.createRef(ctx, owner, repo, branch, sha); err != nil {
			return NoteShareResult{}, err
		}
	case err != nil:
		return NoteShareResult{}, err
	default:
		// A previous attempt may have created the branch before GitHub created
		// the PR. Reuse it only when the difference is the approved note.
		if err := verifyNoteBranch(ctx, gh, upOwner, upRepo, note.Base, owner, branch, filename, content); err != nil {
			return NoteShareResult{}, err
		}
	}
	pr, err := gh.createPR(ctx, upOwner, upRepo, "docs: contribute a ToolBook note", owner+":"+branch, note.Base,
		"One note explicitly shared from ToolBook. Review the Markdown file in Files changed.")
	if err != nil {
		return NoteShareResult{}, err
	}
	return NoteShareResult{PRURL: pr.HTMLURL}, nil
}

func verifyNoteBranch(ctx context.Context, gh *githubClient, upOwner, upRepo, base, owner, branch, filename string, content []byte) error {
	var diff struct {
		TotalCommits int `json:"total_commits"`
		Files        []struct {
			Name   string `json:"filename"`
			SHA    string `json:"sha"`
			Status string `json:"status"`
		} `json:"files"`
	}
	ref := url.PathEscape(base + "..." + owner + ":" + branch)
	if err := gh.call(ctx, http.MethodGet, repoPath(upOwner, upRepo)+"/compare/"+ref, nil, &diff); err != nil {
		return err
	}
	if diff.TotalCommits != 1 || len(diff.Files) != 1 || diff.Files[0].Name != filename ||
		diff.Files[0].SHA != blobSHA(content) || diff.Files[0].Status != "added" {
		return fmt.Errorf("the existing note branch differs from the approved preview")
	}
	return nil
}
