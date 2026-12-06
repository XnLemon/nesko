package github

import (
	"context"
	"errors"
	"fmt"
	"strings"

	gh "github.com/google/go-github/v93/github"
)

// NewRelease describes a GitHub Release to publish.
type NewRelease struct {
	TagName              string
	TargetCommitish      string
	Name                 string
	Body                 string
	Draft                bool
	Prerelease           bool
	MakeLatest           string
	GenerateReleaseNotes bool
}

// ReleaseUpdate contains optional fields to modify on an existing release.
type ReleaseUpdate struct {
	TagName         *string
	TargetCommitish *string
	Name            *string
	Body            *string
	Draft           *bool
	Prerelease      *bool
	MakeLatest      *string
}

// ReleaseNotesInput configures GitHub's release note generator.
type ReleaseNotesInput struct {
	TagName               string
	PreviousTagName       string
	TargetCommitish       string
	ConfigurationFilePath string
}

// ListReleases returns one page of repository releases.
func (c *Client) ListReleases(ctx context.Context, ref RepositoryRef, page PageOptions) ([]*gh.RepositoryRelease, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	releases, _, err := c.api.Repositories.ListReleases(ctx, ref.Owner, ref.Name, page.listOptions())
	if err != nil {
		return nil, fmt.Errorf("list GitHub releases for %s/%s: %w", ref.Owner, ref.Name, err)
	}
	return releases, nil
}

// GetLatestRelease loads the latest published non-prerelease GitHub Release.
func (c *Client) GetLatestRelease(ctx context.Context, ref RepositoryRef) (*gh.RepositoryRelease, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	release, _, err := c.api.Repositories.GetLatestRelease(ctx, ref.Owner, ref.Name)
	if err != nil {
		return nil, fmt.Errorf("get latest GitHub release for %s/%s: %w", ref.Owner, ref.Name, err)
	}
	return release, nil
}

// GetReleaseByTag loads the GitHub Release associated with a tag name.
func (c *Client) GetReleaseByTag(ctx context.Context, ref RepositoryRef, tag string) (*gh.RepositoryRelease, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	tag = strings.TrimSpace(tag)
	if err := validateTagName(tag); err != nil {
		return nil, err
	}
	release, _, err := c.api.Repositories.GetReleaseByTag(ctx, ref.Owner, ref.Name, tag)
	if err != nil {
		return nil, fmt.Errorf("get GitHub release %s/%s tag %s: %w", ref.Owner, ref.Name, tag, err)
	}
	return release, nil
}

// GenerateReleaseNotes uses GitHub's release notes generator for the given tag.
func (c *Client) GenerateReleaseNotes(ctx context.Context, ref RepositoryRef, input ReleaseNotesInput) (*gh.RepositoryReleaseNotes, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	tag := strings.TrimSpace(input.TagName)
	if err := validateTagName(tag); err != nil {
		return nil, err
	}
	request := gh.GenerateNotesRequest{TagName: tag}
	if prev := strings.TrimSpace(input.PreviousTagName); prev != "" {
		request.PreviousTagName = &prev
	}
	if target := strings.TrimSpace(input.TargetCommitish); target != "" {
		request.TargetCommitish = &target
	}
	if cfgPath := strings.TrimSpace(input.ConfigurationFilePath); cfgPath != "" {
		request.ConfigurationFilePath = &cfgPath
	}
	notes, _, err := c.api.Repositories.GenerateReleaseNotes(ctx, ref.Owner, ref.Name, request)
	if err != nil {
		return nil, fmt.Errorf("generate GitHub release notes for %s/%s (%s): %w", ref.Owner, ref.Name, tag, err)
	}
	return notes, nil
}

// CreateRelease creates a GitHub Release and its tag if the tag does not already exist.
func (c *Client) CreateRelease(ctx context.Context, ref RepositoryRef, input NewRelease) (*gh.RepositoryRelease, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	tag := strings.TrimSpace(input.TagName)
	if err := validateTagName(tag); err != nil {
		return nil, err
	}
	request := gh.CreateReleaseRequest{
		TagName:              tag,
		Draft:                &input.Draft,
		Prerelease:           &input.Prerelease,
		GenerateReleaseNotes: &input.GenerateReleaseNotes,
	}
	if target := strings.TrimSpace(input.TargetCommitish); target != "" {
		request.TargetCommitish = &target
	}
	if name := strings.TrimSpace(input.Name); name != "" {
		request.Name = &name
	}
	if body := strings.TrimSpace(input.Body); body != "" {
		request.Body = &body
	}
	if latest := strings.TrimSpace(input.MakeLatest); latest != "" {
		if err := validateMakeLatest(latest); err != nil {
			return nil, err
		}
		request.MakeLatest = &latest
	}
	release, _, err := c.api.Repositories.CreateRelease(ctx, ref.Owner, ref.Name, request)
	if err != nil {
		return nil, fmt.Errorf("create GitHub release %s/%s (%s): %w", ref.Owner, ref.Name, tag, err)
	}
	return release, nil
}

// UpdateRelease updates metadata or publish state of an existing GitHub Release.
func (c *Client) UpdateRelease(ctx context.Context, ref RepositoryRef, releaseID int64, input ReleaseUpdate) (*gh.RepositoryRelease, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	if releaseID < 1 {
		return nil, errors.New("GitHub release ID must be positive")
	}
	request := gh.UpdateReleaseRequest{
		TargetCommitish: input.TargetCommitish,
		Name:            input.Name,
		Body:            input.Body,
		Draft:           input.Draft,
		Prerelease:      input.Prerelease,
	}
	if input.TagName != nil {
		tag := strings.TrimSpace(*input.TagName)
		if err := validateTagName(tag); err != nil {
			return nil, err
		}
		request.TagName = &tag
	}
	if input.MakeLatest != nil {
		latest := strings.TrimSpace(*input.MakeLatest)
		if err := validateMakeLatest(latest); err != nil {
			return nil, err
		}
		request.MakeLatest = &latest
	}
	release, _, err := c.api.Repositories.UpdateRelease(ctx, ref.Owner, ref.Name, releaseID, request)
	if err != nil {
		return nil, fmt.Errorf("update GitHub release %s/%s/%d: %w", ref.Owner, ref.Name, releaseID, err)
	}
	return release, nil
}

func validateTagName(tag string) error {
	if tag == "" || strings.ContainsAny(tag, " \t\r\n?#%") || tag == "." || tag == ".." {
		return errors.New("GitHub release tag name must be a non-empty valid Git tag")
	}
	return nil
}

func validateMakeLatest(value string) error {
	switch value {
	case "true", "false", "legacy":
		return nil
	default:
		return fmt.Errorf("unsupported GitHub release make_latest value %q", value)
	}
}
