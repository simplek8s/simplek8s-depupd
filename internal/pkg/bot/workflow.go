package bot

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/hashicorp/go-version"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/containerd"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/helm"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/k9s"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/kubeadm"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/kubectx"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/linux"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/nerdctl"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/stern"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/gitea"
	log "github.com/sirupsen/logrus"
)

func commitSignKey(keyringFilename string, keyringPassphrase string) *openpgp.Entity {
	if keyringFilename != "" && common.CheckFileExists(keyringFilename) {
		f, err := os.OpenFile(keyringFilename, os.O_RDONLY, 0644)
		common.CheckIfError(err)

		el, err := openpgp.ReadArmoredKeyRing(f)
		common.CheckIfError(err)

		if len(el) > 0 {
			key := el[0]
			if keyringPassphrase != "" {
				err := key.PrivateKey.Decrypt([]byte(keyringPassphrase))
				common.CheckIfError(err)
			}
			return key
		}
	}
	return nil
}

type ParamsUpdate struct {
	Workdir               string
	GitUrl                string
	GitBranchFrom         string
	GitUsername           string
	GitSshPrivateFilename string
	GitPassword           string
	GitNewBranchPrefix    string
	GitCommitMessage      string
	GitKeyringFilename    string
	GitKeyringPassphrase  string
	GitAuthorName         string
	GitAuthorEmail        string
	PullRequestType       string
	PullRequestEndpoint   string
	// Optional. Authenticated requests get a higher rate limit.
	ApiGithubToken string
}

func Update(params ParamsUpdate) {
	log.WithFields(log.Fields{
		"start":  "Update",
		"params": params,
	}).Debug()
	defer log.WithField("end", "Update").Debug()

	// Create workdir
	err := os.MkdirAll(params.Workdir, 0755)
	common.CheckIfError(err)

	// Create `auth` by args
	var auth transport.AuthMethod
	if params.GitSshPrivateFilename != "" && common.CheckFileExists(params.GitSshPrivateFilename) {
		auth, err = ssh.NewPublicKeysFromFile(params.GitUsername, params.GitSshPrivateFilename, params.GitPassword)
		common.CheckIfError(err)
	} else {
		auth = &http.BasicAuth{
			Username: params.GitUsername,
			Password: params.GitPassword,
		}
	}

	// If repossitory does not exists, clone it
	var repository *git.Repository
	var worktree *git.Worktree
	if !common.CheckFileExists(filepath.Join(params.Workdir, ".git")) {
		log.Infof(
			"Cloning repository %q for branch %q at %q ...",
			params.GitUrl,
			params.GitBranchFrom,
			params.Workdir,
		)

		// Clone repository
		repository, err = git.PlainClone(
			params.Workdir,
			false,
			&git.CloneOptions{
				Auth:              auth,
				Depth:             1,
				RecurseSubmodules: 0, // Do not clone submodules
				ReferenceName:     plumbing.NewBranchReferenceName(params.GitBranchFrom),
				SingleBranch:      false,
				Tags:              git.NoTags,
				URL:               params.GitUrl,
			},
		)
		common.CheckIfError(err)

		// Open worktree
		worktree, err = repository.Worktree()
		common.CheckIfError(err)
	} else {
		log.Infof("Repository already exists at %q", params.Workdir)

		// Open repository
		if repository == nil {
			repository, err = git.PlainOpen(params.Workdir)
			common.CheckIfError(err)
		}

		// Open worktree
		worktree, err = repository.Worktree()
		common.CheckIfError(err)

		// Fetch all branches
		log.Infof("Fetching from repository %q ...", params.GitUrl)
		err = repository.Fetch(&git.FetchOptions{
			Auth:      auth,
			Depth:     1,
			Force:     true,
			RemoteURL: params.GitUrl,
			Tags:      git.NoTags,
		})
		// Ignore "already up-to-date"
		if !errors.Is(err, git.NoErrAlreadyUpToDate) {
			common.CheckIfError(err)
		}

		// Fetch latest commit from branch
		var ref *plumbing.Reference
		ref, err = repository.Reference(plumbing.NewRemoteReferenceName(git.DefaultRemoteName, params.GitBranchFrom), true)
		common.CheckIfError(err)
		hash := ref.Hash()

		// Reset Hard current worktree
		log.Infof("Hard-resetting to the commit %s that refers to %q ...", hash, ref.Name())
		err = worktree.Reset(&git.ResetOptions{
			Commit: hash,
			Mode:   git.HardReset,
		})
		common.CheckIfError(err)
	}

	// For each dependency
	dependencies := []dependency.Dependency{
		&linux.DependencyLinux{},
		&containerd.DependencyContainerd{},
		&helm.DependencyHelm{},
		&k9s.DependencyK9s{},
		&kubeadm.DependencyKubeadm{},
		&kubectx.DependencyKubectx{},
		&nerdctl.DependencyNerdctl{},
		&stern.DependencyStern{},
	}

	for _, d := range dependencies {
		log.Infof("Checking dependency %q ...", d.Name())

		// Fetch commited dependency version
		commitedVersion, err := d.FetchCommitedVersion(params.Workdir)
		common.CheckIfError(err)

		// Fetch latest online dependency version
		latestVersion, err := d.FetchLatestVersion(dependency.ParamsFetchLatestVersion{
			GithubToken: params.ApiGithubToken,
		})
		common.CheckIfError(err)

		// Continue if latest online dependency version is not newest than commited
		oldVersion, err := version.NewVersion(commitedVersion)
		common.CheckIfError(err)
		newVersion, err := version.NewVersion(latestVersion)
		common.CheckIfError(err)
		if newVersion.LessThanOrEqual(oldVersion) {
			log.Infof(
				"For %q same version fetched %q, skipping ...",
				d.Name(),
				commitedVersion,
			)
			continue
		}
		log.Infof(
			"For %q commited version %q, new version %q fetched",
			d.Name(),
			commitedVersion,
			latestVersion,
		)

		// Create new branch references
		newBranchName := fmt.Sprintf("%s%s-%s", params.GitNewBranchPrefix, d.Name(), newVersion)
		newBranchReference := plumbing.NewBranchReferenceName(newBranchName)
		newBranchRemoteReference := plumbing.NewRemoteReferenceName(git.DefaultRemoteName, newBranchName)

		// Skip if new branch already exists
		if iter, err := repository.References(); err != nil {
			common.CheckIfError(err)
		} else {
			defer iter.Close()
			err := iter.ForEach(func(r *plumbing.Reference) error {
				if r.Name() == newBranchRemoteReference {
					return errors.New("")
				}
				return nil
			})
			if err != nil {
				log.Infof("Branch already exists %q, skipping ...\n", newBranchName)

				continue
			}
		}

		// Create a new branch
		log.Infof("Creating new branch %q\n", newBranchName)
		headRef, err := repository.Head()
		common.CheckIfError(err)
		ref := plumbing.NewHashReference(newBranchReference, headRef.Hash())
		err = repository.Storer.SetReference(ref)
		common.CheckIfError(err)

		// Change worktree to the new branch
		err = worktree.Checkout(&git.CheckoutOptions{
			Branch: newBranchReference,
		})
		common.CheckIfError(err)

		// Set new dependency version
		err = d.SetVersion(params.Workdir, latestVersion)
		common.CheckIfError(err)

		// Commit changes
		log.Infof("Commiting changes for files %q ...", d.Files())
		for _, file := range d.Files() {
			_, err = worktree.Add(file)
			common.CheckIfError(err)
		}
		commitMessage := fmt.Sprintf(params.GitCommitMessage, d.Name(), latestVersion)
		opts := &git.CommitOptions{
			Author: &object.Signature{
				Name:  params.GitAuthorName,
				Email: params.GitAuthorEmail,
				When:  time.Now(),
			},
		}

		// Sign commit
		signKey := commitSignKey(params.GitKeyringFilename, params.GitKeyringPassphrase)
		if signKey != nil {
			log.Infof("Signing commit with keyring %q ...", params.GitKeyringFilename)
			opts.SignKey = signKey
		}
		objHash, err := worktree.Commit(commitMessage, opts)
		common.CheckIfError(err)
		_, err = repository.CommitObject(objHash)
		common.CheckIfError(err)

		// Push to remote repository
		log.Infof("Pushing to repository %q ...", params.GitUrl)
		err = repository.Push(&git.PushOptions{
			RemoteName: git.DefaultRemoteName,
			Auth:       auth,
		})
		common.CheckIfError(err)

		// Pull request

		switch params.PullRequestType {
		case "gitea":
			log.Infof(
				"Creating Pull Request for Gitea at %q for branch %q ...",
				params.PullRequestEndpoint,
				newBranchName,
			)
			pullRequestGitea(
				params.PullRequestEndpoint,
				params.GitUsername,
				params.GitPassword,
				params.GitUrl,
				params.GitBranchFrom,
				newBranchName,
				commitMessage,
			)
		}
	}

	log.Info("Done")
}

func calculateOwnerRepoFromGitUrl(gitUrl string) (owner string, repo string) {
	u, _ := url.Parse(gitUrl)
	repo = path.Base(u.Path)
	repo = strings.TrimSuffix(repo, ".git")
	owner = path.Base(path.Dir(u.Path))
	return
}

func pullRequestGitea(
	pullRequestEndpoint string,
	gitUsername string,
	gitPassword string,
	gitUrl string,
	gitBranchFrom string,
	newBranchName string,
	commitMessage string,
) {
	g := &gitea.Gitea{
		Endpoint: pullRequestEndpoint,
	}
	g.AuthBasic(gitUsername, gitPassword, nil)

	owner, repo := calculateOwnerRepoFromGitUrl(gitUrl)

	// Fetch labels
	var labelId int64
	labels, err := g.GetAllLabels(owner, repo, nil, nil)
	common.CheckIfError(err)
	for _, label := range labels {
		if label.Name == "upgrade" {
			labelId = label.Id
			break
		}
	}

	// Create the Pull Request
	body := gitea.GiteaPullRequest{
		Base:   gitBranchFrom,
		Head:   newBranchName,
		Labels: []int64{labelId},
		Title:  commitMessage,
	}
	var r []byte
	r, err = g.CreatePullRequest(owner, repo, body)
	log.WithField("r", string(r)).Debug()
	common.CheckIfError(err)
}
