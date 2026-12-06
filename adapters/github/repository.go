package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	gh "github.com/google/go-github/v93/github"
)

const (
	defaultForkPollInterval = 1500 * time.Millisecond
	defaultForkPollTimeout  = 45 * time.Second
)

// GetRepository loads repository metadata, including clone URLs and default branch.
func (c *Client) GetRepository(ctx context.Context, ref RepositoryRef) (*gh.Repository, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	repository, _, err := c.api.Repositories.Get(ctx, ref.Owner, ref.Name)
	if err != nil {
		return nil, fmt.Errorf("get GitHub repository %s/%s: %w", ref.Owner, ref.Name, err)
	}
	return repository, nil
}

// GetAuthenticatedUser returns the account represented by the configured credentials.
func (c *Client) GetAuthenticatedUser(ctx context.Context) (*gh.User, error) {
	user, _, err := c.api.Users.Get(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("get authenticated GitHub user: %w", err)
	}
	return user, nil
}

// CreateFork requests a fork. GitHub may accept the request before the fork is
// ready; that accepted response is returned as success with repository metadata.
// Callers can poll WaitForFork with the returned owner's and name's values.
func (c *Client) CreateFork(ctx context.Context, source RepositoryRef, organization string) (*gh.Repository, error) {
	if err := source.validate(); err != nil {
		return nil, err
	}
	request := gh.CreateForkRequest{}
	if organization = strings.TrimSpace(organization); organization != "" {
		request.Organization = &organization
	}
	repository, _, err := c.api.Repositories.CreateFork(ctx, source.Owner, source.Name, request)
	if err != nil {
		var accepted *gh.AcceptedError
		if errors.As(err, &accepted) {
			return repository, nil
		}
		return repository, fmt.Errorf("create fork of %s/%s: %w", source.Owner, source.Name, err)
	}
	return repository, nil
}

// WaitForFork polls GetRepository until the fork exists and responds cleanly or the timeout expires.
func (c *Client) WaitForFork(ctx context.Context, fork RepositoryRef, interval, timeout time.Duration) (*gh.Repository, error) {
	if err := fork.validate(); err != nil {
		return nil, err
	}
	if interval <= 0 {
		interval = defaultForkPollInterval
	}
	if timeout <= 0 {
		timeout = defaultForkPollTimeout
	}
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var lastErr error
	for {
		repository, err := c.GetRepository(waitCtx, fork)
		if err == nil {
			return repository, nil
		}
		lastErr = err
		if !isRetryableForkError(err) {
			return nil, err
		}
		timer := time.NewTimer(interval)
		select {
		case <-waitCtx.Done():
			timer.Stop()
			return nil, fmt.Errorf("wait for GitHub fork %s/%s: %w (last error: %v)", fork.Owner, fork.Name, waitCtx.Err(), lastErr)
		case <-timer.C:
		}
	}
}

func isRetryableForkError(err error) bool {
	var ghErr *gh.ErrorResponse
	if errors.As(err, &ghErr) && ghErr.Response != nil {
		status := ghErr.Response.StatusCode
		return status == http.StatusNotFound || status == http.StatusAccepted || status == http.StatusServiceUnavailable
	}
	return false
}

// ListTags returns one page of Git tags for the repository.
func (c *Client) ListTags(ctx context.Context, ref RepositoryRef, page PageOptions) ([]*gh.RepositoryTag, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	tags, _, err := c.api.Repositories.ListTags(ctx, ref.Owner, ref.Name, page.listOptions())
	if err != nil {
		return nil, fmt.Errorf("list GitHub tags for %s/%s: %w", ref.Owner, ref.Name, err)
	}
	return tags, nil
}

// ListBranches returns one page of branches for the repository.
func (c *Client) ListBranches(ctx context.Context, ref RepositoryRef, page PageOptions) ([]*gh.Branch, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	branches, _, err := c.api.Repositories.ListBranches(ctx, ref.Owner, ref.Name, &gh.BranchListOptions{
		ListOptions: *page.listOptions(),
	})
	if err != nil {
		return nil, fmt.Errorf("list GitHub branches for %s/%s: %w", ref.Owner, ref.Name, err)
	}
	return branches, nil
}

// GetFileContent reads a single UTF-8 file from the repository at an optional ref.
func (c *Client) GetFileContent(ctx context.Context, ref RepositoryRef, path, gitRef string) (string, error) {
	if err := ref.validate(); err != nil {
		return "", err
	}
	path = strings.TrimSpace(strings.TrimPrefix(path, "/"))
	if path == "" || strings.Contains(path, "..") {
		return "", errors.New("valid repository file path is required")
	}
	var opts *gh.RepositoryContentGetOptions
	if gitRef = strings.TrimSpace(gitRef); gitRef != "" {
		opts = &gh.RepositoryContentGetOptions{Ref: gitRef}
	}
	fileContent, _, _, err := c.api.Repositories.GetContents(ctx, ref.Owner, ref.Name, path, opts)
	if err != nil {
		return "", fmt.Errorf("get GitHub file %s/%s:%s: %w", ref.Owner, ref.Name, path, err)
	}
	if fileContent == nil {
		return "", fmt.Errorf("GitHub path %s/%s:%s is not a file", ref.Owner, ref.Name, path)
	}
	decoded, err := fileContent.GetContent()
	if err != nil {
		return "", fmt.Errorf("decode GitHub file %s/%s:%s: %w", ref.Owner, ref.Name, path, err)
	}
	return decoded, nil
}

// ListTree returns file paths in the repository tree for the given branch or SHA.
func (c *Client) ListTree(ctx context.Context, ref RepositoryRef, treeSHA string, recursive bool) ([]string, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	treeSHA = strings.TrimSpace(treeSHA)
	if treeSHA == "" {
		treeSHA = "HEAD"
	}
	tree, _, err := c.api.Git.GetTree(ctx, ref.Owner, ref.Name, treeSHA, recursive)
	if err != nil {
		return nil, fmt.Errorf("list GitHub tree for %s/%s (%s): %w", ref.Owner, ref.Name, treeSHA, err)
	}
	paths := make([]string, 0, len(tree.Entries))
	for _, entry := range tree.Entries {
		if entry.GetType() == "blob" && entry.GetPath() != "" {
			paths = append(paths, entry.GetPath())
		}
	}
	return paths, nil
}
