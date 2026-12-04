package provider

import (
	"strconv"
	"strings"
	"time"
)

type wireUser struct {
	Login   string `json:"login"`
	ID      int64  `json:"id"`
	HTMLURL string `json:"html_url"`
}

func (u *wireUser) user() User {
	if u == nil {
		return User{}
	}
	return User{Login: u.Login, ID: strconv.FormatInt(u.ID, 10), URL: u.HTMLURL}
}

func (u *wireUser) login() string {
	if u == nil {
		return ""
	}
	return u.Login
}

type wireLabel struct {
	Name, Color, Description string
}

type wireMilestone struct {
	ID          int64      `json:"id"`
	Number      int        `json:"number"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueOn       *time.Time `json:"due_on"`
	State       string     `json:"state"`
}

type wireIssue struct {
	ID          int64          `json:"id"`
	Number      int            `json:"number"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	State       string         `json:"state"`
	StateReason string         `json:"state_reason"`
	User        *wireUser      `json:"user"`
	Labels      []wireLabel    `json:"labels"`
	Milestone   *wireMilestone `json:"milestone"`
	Assignees   []wireUser     `json:"assignees"`
	Locked      bool           `json:"locked"`
	IsLocked    bool           `json:"is_locked"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	ClosedAt    *time.Time     `json:"closed_at"`
	HTMLURL     string         `json:"html_url"`
	PullRequest *struct{}      `json:"pull_request"`
}

func (w *wireIssue) issue() Issue {
	i := Issue{ID: w.ID, Number: w.Number, Title: w.Title, Body: w.Body, State: strings.ToLower(w.State),
		StateReason: strings.ToLower(w.StateReason), Author: w.User.user(), Locked: w.Locked || w.IsLocked,
		Created: w.CreatedAt, Updated: w.UpdatedAt, Closed: w.ClosedAt, URL: w.HTMLURL}
	if i.StateReason != "completed" && i.StateReason != "not_planned" {
		i.StateReason = ""
	}
	for _, l := range w.Labels {
		i.Labels = append(i.Labels, l.Name)
	}
	if w.Milestone != nil {
		i.MilestoneID, i.MilestoneNumber = w.Milestone.ID, w.Milestone.Number
	}
	for _, a := range w.Assignees {
		i.Assignees = append(i.Assignees, a.Login)
	}
	return i
}

type wireRepoRef struct {
	FullName string `json:"full_name"`
}

type wireBranch struct {
	Ref  string       `json:"ref"`
	SHA  string       `json:"sha"`
	Repo *wireRepoRef `json:"repo"`
}

type wirePull struct {
	Head           wireBranch `json:"head"`
	Base           wireBranch `json:"base"`
	Draft          bool       `json:"draft"`
	Merged         bool       `json:"merged"`
	MergedAt       *time.Time `json:"merged_at"`
	MergedBy       *wireUser  `json:"merged_by"`
	MergeBase      string     `json:"merge_base"`
	MergeCommitSHA string     `json:"merge_commit_sha"`
}

func (w *wirePull) pull() *Pull {
	p := &Pull{HeadRef: w.Head.Ref, HeadSHA: w.Head.SHA, BaseRef: w.Base.Ref, BaseSHA: w.Base.SHA, MergeBase: w.MergeBase,
		MergeSHA: w.MergeCommitSHA, Draft: w.Draft, Merged: w.Merged || w.MergedAt != nil, MergedAt: w.MergedAt, MergedBy: w.MergedBy.login()}
	if w.Head.Repo != nil {
		p.HeadRepo = w.Head.Repo.FullName
	}
	p.Fork = w.Head.Repo == nil || w.Base.Repo == nil || !strings.EqualFold(w.Head.Repo.FullName, w.Base.Repo.FullName)
	return p
}

type wireComment struct {
	ID        int64     `json:"id"`
	IssueURL  string    `json:"issue_url"`
	PullURL   string    `json:"pull_request_url"`
	User      *wireUser `json:"user"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// trailingInt parses the number at the end of an API URL (…/issues/12).
func trailingInt(u string) int {
	if i := strings.LastIndex(u, "/"); i >= 0 {
		n, _ := strconv.Atoi(u[i+1:])
		return n
	}
	return 0
}

type wireAsset struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Size          int64  `json:"size"`
	ContentType   string `json:"content_type"`
	DownloadCount int    `json:"download_count"`
	URL           string `json:"url"`
	BrowserURL    string `json:"browser_download_url"`
}

type wireRelease struct {
	ID         int64       `json:"id"`
	Tag        string      `json:"tag_name"`
	Target     string      `json:"target_commitish"`
	Name       string      `json:"name"`
	Body       string      `json:"body"`
	Draft      bool        `json:"draft"`
	Prerelease bool        `json:"prerelease"`
	Author     *wireUser   `json:"author"`
	CreatedAt  time.Time   `json:"created_at"`
	Published  *time.Time  `json:"published_at"`
	HTMLURL    string      `json:"html_url"`
	Assets     []wireAsset `json:"assets"`
}

func (w *wireRelease) release(apiAssets bool) Release {
	r := Release{ID: w.ID, Tag: w.Tag, Target: w.Target, Title: w.Name, Notes: w.Body, Draft: w.Draft, Prerelease: w.Prerelease,
		Author: w.Author.user(), Created: w.CreatedAt, URL: w.HTMLURL}
	if w.Published != nil {
		r.Published = *w.Published
	}
	for _, a := range w.Assets {
		ra := Asset{ID: a.ID, Name: a.Name, Size: a.Size, ContentType: a.ContentType, Downloads: a.DownloadCount, URL: a.BrowserURL}
		if apiAssets && a.URL != "" {
			ra.URL, ra.API = a.URL, true
		}
		r.Assets = append(r.Assets, ra)
	}
	return r
}

type wireRepo struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	DefaultBranch string `json:"default_branch"`
	Private       bool   `json:"private"`
	Size          int64  `json:"size"`
	CloneURL      string `json:"clone_url"`
	HTMLURL       string `json:"html_url"`
}

func (w *wireRepo) info() *Info {
	return &Info{Name: w.Name, Description: w.Description, DefaultBranch: w.DefaultBranch, Private: w.Private, SizeKB: w.Size, CloneURL: w.CloneURL, WebURL: w.HTMLURL}
}
