package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	log "github.com/sirupsen/logrus"
)

type GithubUser struct {
	Login             string `json:"login"`
	Id                int    `json:"id"`
	NodeId            string `json:"node_id"`
	AvatarUrl         string `json:"avatar_url"`
	GravatarId        string `json:"gravatar_id"`
	Url               string `json:"url"`
	HtmlUrl           string `json:"html_url"`
	FollowersUrl      string `json:"followers_url"`
	FollowingUrl      string `json:"following_url"`
	GistsUrl          string `json:"gists_url"`
	StarredUrl        string `json:"starred_url"`
	SubscriptionsUrl  string `json:"subscriptions_url"`
	OrganizationsUrl  string `json:"organizations_url"`
	ReposUrl          string `json:"repos_url"`
	EventsUrl         string `json:"events_url"`
	ReceivedEventsUrl string `json:"received_events_url"`
	Type              string `json:"type"`
	SiteAdmin         bool   `json:"site_admin"`
}

type GithubAsset struct {
	Url                string     `json:"url"`
	Id                 int        `json:"id"`
	NodeId             string     `json:"node_id"`
	Name               string     `json:"name"`
	Label              string     `json:"label"`
	Uploader           GithubUser `json:"uploader"`
	ContentType        string     `json:"content_type"`
	State              string     `json:"state"`
	Size               int        `json:"size"`
	DownloadCount      int        `json:"download_count"`
	CreatedAt          string     `json:"created_at"`
	UpdatedAt          string     `json:"uploaded_at"`
	BrowserDownloadUrl string     `json:"browser_download_url"`
}

type GithubReactions struct {
	Url        string `json:"url"`
	TotalCount int    `json:"total_count"`
	Plus1      int    `json:"+1"`
	Minus1     int    `json:"-1"`
	Laugh      int    `json:"laugh"`
	Hooray     int    `json:"hooray"`
	Confused   int    `json:"confused"`
	Heart      int    `json:"heart"`
	Rocket     int    `json:"rocket"`
	Eyes       int    `json:"eyes"`
}

type GithubLatestRelease struct {
	Url             string          `json:"url"`
	AssetsUrl       string          `json:"assets_url"`
	UploadUrl       string          `json:"upload_url"`
	HtmlUrl         string          `json:"html_url"`
	Id              int             `json:"id"`
	Author          GithubUser      `json:"author"`
	NodeId          string          `json:"node_id"`
	TagName         string          `json:"tag_name"`
	TargetCommitish string          `json:"target_commitish"`
	Name            string          `json:"name"`
	Draft           bool            `json:"draft"`
	Prerelease      bool            `json:"prerelease"`
	CreatedAt       string          `json:"created_at"`
	PublishedAt     string          `json:"published_at"`
	Assets          []GithubAsset   `json:"assets"`
	TarballUrl      string          `json:"tarball_url"`
	ZipballUrl      string          `json:"zipball_url"`
	Body            string          `json:"body"`
	Reactions       GithubReactions `json:"reactions"`
}

type GithubRefObject struct {
	Sha  string `json:"sha"`
	Type string `json:"type"`
	Url  string `json:"url"`
}

type GithubRef struct {
	Ref    string          `json:"ref"`
	NodeId string          `json:"node_id"`
	Url    string          `json:"url"`
	Object GithubRefObject `json:"object"`
}

type GithubTagger struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Date  string `json:"date"`
}

type GithubVerification struct {
	Verified  bool   `json:"verification"`
	Reason    string `json:"reason"`
	Signature string `json:"signature"`
	Payload   string `json:"payload"`
}

type GithubTag struct {
	NodeId       string             `json:"node_id"`
	Sha          string             `json:"sha"`
	Url          string             `json:"url"`
	Tagger       GithubTagger       `json:"tagger"`
	Object       GithubRefObject    `json:"object"`
	Tag          string             `json:"tag"`
	Message      string             `json:"message"`
	Verification GithubVerification `json:"verification"`
}

func FetchLatestTagNameWithoutVersionPrefix(project string, token *string) (tagName string, err error) {
	version, err := FetchLatestTagName(project, token)
	if err != nil {
		return "", err
	}
	if string(version[0]) == "v" {
		version = version[1:]
	}
	return version, nil
}

func FetchLatestTagName(project string, token *string) (tagName string, err error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", project)

	release := &GithubLatestRelease{}
	if err := httpGetToObject(url, token, release); err != nil {
		return "", err
	}

	tagName = release.TagName
	return
}

func FetchHashFromTagHash(project string, tagHash string, token *string) (hash string, err error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/git/tags/%s", project, tagHash)

	tagObj := &GithubTag{}
	if err := httpGetToObject(url, token, tagObj); err != nil {
		return "", err
	}

	if tagObj.Object.Type == "commit" {
		hash = tagObj.Object.Sha
		return
	} else {
		err = fmt.Errorf("unknown ref type %s", tagObj.Object.Type)
		return
	}
}

// ref could be "tags/<tag name>" for tags or "heads/<branch name>" for branches
func FetchHash(project string, ref string, token *string) (hash string, err error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/git/ref/%s", project, ref)

	refObj := &GithubRef{}
	if err := httpGetToObject(url, token, refObj); err != nil {
		return "", err
	}

	if refObj.Object.Type == "commit" {
		hash = refObj.Object.Sha
		return
	} else if refObj.Object.Type == "tag" {
		hash, err = FetchHashFromTagHash(project, refObj.Object.Sha, token)
		return
	} else {
		err = fmt.Errorf("unknown ref type %s", refObj.Object.Type)
		return
	}
}

func httpGetToObject(url string, bearer *string, v any) error {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	common.CheckIfError(err)

	if bearer != nil && len(*bearer) > 0 {
		request.Header.Add("Authorization", fmt.Sprintf("Bearer %s", *bearer))
	}

	var response *http.Response
	response, err = http.DefaultClient.Do(request)
	common.CheckIfError(err)
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		err = fmt.Errorf("http status code want %d, got %d", http.StatusOK, response.StatusCode)
		log.WithField("body", func() string {
			r, _ := io.ReadAll(response.Body)
			return string(r)
		}()).Error(err)
		return err
	}

	err = json.NewDecoder(response.Body).Decode(v)
	common.CheckIfError(err)
	log.Debug(v)

	return nil
}
