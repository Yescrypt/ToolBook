// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package sync

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/community"
	"github.com/Yescrypt/ToolBook/internal/store"
)

const (
	communityOwner    = "Yescrypt"
	communityRepo     = "ToolBook"
	communityBase     = "main"
	bookBranchPrefix  = "toolbook-books-"
	communityManifest = "docs/site/community-books.json"
)

var (
	ErrBookShareSelection = errors.New("review the selected books and their public metadata")
	ErrBookShareChanged   = errors.New("a selected book changed; review the selection again")
	ErrBookShareOwner     = errors.New("only the submitting GitHub account can request removal")
	ErrBookShareBusy      = errors.New("a book contribution is already in progress")
)

type BookShareMetadata struct {
	Title       string `json:"title"`
	Author      string `json:"author"`
	Uploader    string `json:"uploader"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

type BookShareItem struct {
	ID        int64             `json:"id"`
	Updated   string            `json:"updated"`
	Metadata  BookShareMetadata `json:"metadata"`
	PDFURL    string            `json:"pdf_url"`
	CoverURL  string            `json:"cover_url,omitempty"`
	SourceURL string            `json:"source_url"`
	License   string            `json:"license"`
}

type BookShareResult struct {
	PRURL            string            `json:"pr_url,omitempty"`
	AlreadyPublished bool              `json:"already_published,omitempty"`
	PublishedIDs     map[string]string `json:"published_ids,omitempty"`
}

func (svc *Service) ShareBooks(ctx context.Context, items []BookShareItem) (BookShareResult, error) {
	if len(items) == 0 || len(items) > 100 {
		return BookShareResult{}, ErrBookShareSelection
	}
	if !svc.bookShare.TryLock() {
		return BookShareResult{}, ErrBookShareBusy
	}
	defer svc.bookShare.Unlock()

	locals := make(map[int64]store.Book, len(items))
	for _, item := range items {
		if item.ID < 1 || locals[item.ID].ID != 0 {
			return BookShareResult{}, ErrBookShareSelection
		}
		book, err := svc.st.GetBook(ctx, item.ID)
		if err != nil {
			return BookShareResult{}, err
		}
		if book.PrivateOnly || book.Updated != item.Updated || item.Metadata != (BookShareMetadata{
			Title: book.Title, Author: book.Author, Uploader: book.Uploader,
			Description: book.Description, Category: book.Category,
		}) {
			return BookShareResult{}, ErrBookShareChanged
		}
		locals[item.ID] = book
	}
	token, err := GetToken(ctx)
	if err != nil {
		return BookShareResult{}, err
	}
	gh := newGithubClient(svc.apiBase, token)
	login, err := gh.user(ctx)
	if err != nil {
		return BookShareResult{}, err
	}
	owner := strings.ToLower(login)
	ids := make(map[string]string, len(items))
	add := make(map[string]community.Book, len(items))
	for _, item := range items {
		book := locals[item.ID]
		id := book.CommunityID
		if !strings.HasPrefix(id, owner+"-") {
			digest := sha256.Sum256([]byte(strings.ToLower(book.Title + "\x00" + book.Author)))
			id = fmt.Sprintf("%s-%x", owner, digest[:16])
		}
		entry := community.Book{
			ID: id, Owner: owner, Title: book.Title, Author: book.Author, Uploader: book.Uploader,
			Description: book.Description, Category: book.Category,
			PDFURL: strings.TrimSpace(item.PDFURL), CoverURL: strings.TrimSpace(item.CoverURL),
			SourceURL: strings.TrimSpace(item.SourceURL), License: strings.TrimSpace(item.License),
		}
		if err := community.ValidateBook(entry); err != nil {
			return BookShareResult{}, fmt.Errorf("%w: %v", ErrBookShareSelection, err)
		}
		if _, duplicate := add[id]; duplicate {
			return BookShareResult{}, ErrBookShareSelection
		}
		add[id] = entry
		ids[strconv.FormatInt(item.ID, 10)] = id
	}

	result, err := publishCommunityChange(ctx, gh, login, add, "")
	if err != nil {
		return BookShareResult{}, err
	}
	result.PublishedIDs = ids
	for key, id := range ids {
		localID, _ := strconv.ParseInt(key, 10, 64)
		if err := svc.st.SetBookShare(ctx, localID, id, result.PRURL); err != nil {
			// The public PR has already been opened. Return it even if the local badge could not be saved.
			svc.log.WarnContext(ctx, "record book share", "err", err)
		}
	}
	return result, nil
}

func (svc *Service) RemoveCommunityBook(ctx context.Context, id string) (BookShareResult, error) {
	if id == "" || len(id) > 104 {
		return BookShareResult{}, ErrBookShareSelection
	}
	if !svc.bookShare.TryLock() {
		return BookShareResult{}, ErrBookShareBusy
	}
	defer svc.bookShare.Unlock()
	token, err := GetToken(ctx)
	if err != nil {
		return BookShareResult{}, err
	}
	gh := newGithubClient(svc.apiBase, token)
	login, err := gh.user(ctx)
	if err != nil {
		return BookShareResult{}, err
	}
	return publishCommunityChange(ctx, gh, login, nil, id)
}

func readCommunityAt(ctx context.Context, gh *githubClient, tree string) (community.Catalogue, error) {
	files := make(map[string]string)
	if err := listDir(ctx, gh, communityOwner, communityRepo, tree, "docs/site", files); err != nil {
		return community.Catalogue{}, err
	}
	sha := files[communityManifest]
	if sha == "" {
		return community.Catalogue{}, fmt.Errorf("the upstream community manifest is missing")
	}
	var blob struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := gh.call(ctx, http.MethodGet, repoPath(communityOwner, communityRepo)+"/git/blobs/"+url.PathEscape(sha), nil, &blob); err != nil {
		return community.Catalogue{}, err
	}
	if blob.Encoding != "base64" || len(blob.Content) > 3*community.MaxCatalogueBytes {
		return community.Catalogue{}, fmt.Errorf("unexpected community manifest encoding or size")
	}
	raw, err := base64.StdEncoding.DecodeString(blob.Content)
	if err != nil {
		return community.Catalogue{}, err
	}
	return community.Parse(raw)
}

func updateCommunity(c community.Catalogue, login string, add map[string]community.Book, remove string) (community.Catalogue, bool, error) {
	byID := make(map[string]community.Book, len(c.Books))
	for _, book := range c.Books {
		byID[book.ID] = book
	}
	if remove != "" {
		book, found := byID[remove]
		if !found {
			return c, false, nil
		}
		if !strings.EqualFold(book.Owner, login) {
			return c, false, ErrBookShareOwner
		}
		delete(byID, remove)
	} else {
		changed := false
		for id, book := range add {
			if old, found := byID[id]; found && !strings.EqualFold(old.Owner, login) {
				return c, false, ErrBookShareOwner
			}
			if byID[id] != book {
				byID[id] = book
				changed = true
			}
		}
		if !changed {
			return c, false, nil
		}
	}
	c.Books = make([]community.Book, 0, len(byID))
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		c.Books = append(c.Books, byID[id])
	}
	return c, true, nil
}

func publishCommunityChange(ctx context.Context, gh *githubClient, login string, add map[string]community.Book, remove string) (BookShareResult, error) {
	parent, err := gh.refSHA(ctx, communityOwner, communityRepo, communityBase)
	if err != nil {
		return BookShareResult{}, err
	}
	tree, err := gh.commitTree(ctx, communityOwner, communityRepo, parent)
	if err != nil {
		return BookShareResult{}, err
	}
	catalogue, err := readCommunityAt(ctx, gh, tree)
	if err != nil {
		return BookShareResult{}, err
	}
	catalogue, changed, err := updateCommunity(catalogue, login, add, remove)
	if err != nil || !changed {
		return BookShareResult{AlreadyPublished: !changed && err == nil}, err
	}
	raw, err := json.MarshalIndent(catalogue, "", "  ")
	if err != nil {
		return BookShareResult{}, err
	}
	if _, err := community.Parse(raw); err != nil {
		return BookShareResult{}, fmt.Errorf("%w: %v", ErrBookShareSelection, err)
	}
	raw = append(raw, '\n')
	owner, repo, err := shareHeadRepo(ctx, gh, communityOwner, communityRepo, communityBase)
	if err != nil {
		return BookShareResult{}, err
	}
	if !strings.EqualFold(owner, login) {
		return BookShareResult{}, ErrBookShareOwner
	}
	digest := sha256.Sum256(raw)
	branch := fmt.Sprintf("%s%x", bookBranchPrefix, digest[:16])
	if _, err := gh.refSHA(ctx, owner, repo, branch); errors.Is(err, errNotFound) {
		// Use the reviewed upstream snapshot as the parent, including on a stale fork.
		// GitHub forks share the same Git object network.
		head, err := commitChanges(ctx, gh, owner, repo, parent, map[string][]byte{communityManifest: raw}, nil, "docs: update the ToolBook community library")
		if err != nil {
			return BookShareResult{}, err
		}
		if err := gh.createRef(ctx, owner, repo, branch, head); err != nil {
			return BookShareResult{}, err
		}
	} else if err != nil {
		return BookShareResult{}, err
	}
	if err := verifyCommunityBranch(ctx, gh, owner, branch, raw); err != nil {
		return BookShareResult{}, err
	}
	pr, err := gh.findOpenPR(ctx, communityOwner, communityRepo, owner, branch, communityBase)
	if err != nil {
		return BookShareResult{}, err
	}
	if pr == nil {
		pr, err = gh.createPR(ctx, communityOwner, communityRepo, "Update the ToolBook community library", owner+":"+branch, communityBase,
			"Review the public book metadata and its publisher links in Files changed.")
		if err != nil {
			return BookShareResult{}, err
		}
	}
	return BookShareResult{PRURL: pr.HTMLURL}, nil
}

func verifyCommunityBranch(ctx context.Context, gh *githubClient, owner, branch string, raw []byte) error {
	var diff struct {
		TotalCommits int `json:"total_commits"`
		Files        []struct {
			Name   string `json:"filename"`
			SHA    string `json:"sha"`
			Status string `json:"status"`
		} `json:"files"`
	}
	ref := url.PathEscape(communityBase + "..." + owner + ":" + branch)
	if err := gh.call(ctx, http.MethodGet, repoPath(communityOwner, communityRepo)+"/compare/"+ref, nil, &diff); err != nil {
		return err
	}
	if diff.TotalCommits != 1 || len(diff.Files) != 1 || diff.Files[0].Name != communityManifest ||
		diff.Files[0].SHA != blobSHA(raw) || diff.Files[0].Status != "modified" {
		return fmt.Errorf("the community book branch differs from the approved change")
	}
	return nil
}
