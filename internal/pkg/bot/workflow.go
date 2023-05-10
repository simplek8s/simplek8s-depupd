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
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/kubecmd"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/kubectx"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/nerdctl"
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

func Update(
	workdir string,
	gitUrl string,
	gitBranchFrom string,
	gitUsername string,
	gitSshPrivateFilename string,
	gitPassword string,
	gitNewBranchPrefix string,
	gitCommitMessage string,
	gitKeyringFilename string,
	gitKeyringPassphrase string,
	gitAuthorName string,
	gitAuthorEmail string,
	pullRequestType string,
	pullRequestEndpoint string,
) {
	log.WithFields(log.Fields{
		"start":                 "Update",
		"workdir":               workdir,
		"gitUrl":                gitUrl,
		"gitBranchFrom":         gitBranchFrom,
		"gitUsername":           gitUsername,
		"gitSshPrivateFilename": gitSshPrivateFilename,
		"gitPassword":           gitPassword,
		"gitNewBranchPrefix":    gitNewBranchPrefix,
		"gitCommitMessage":      gitCommitMessage,
		"gitKeyringFilename":    gitKeyringFilename,
		"gitKeyringPassphrase":  gitKeyringPassphrase,
		"gitAuthorName":         gitAuthorName,
		"gitAuthorEmail":        gitAuthorEmail,
	}).Debug()
	defer log.WithField("end", "Update").Debug()

	// Create workdir
	err := os.MkdirAll(workdir, 0755)
	common.CheckIfError(err)

	var repository *git.Repository

	// Create `auth` by args
	var auth transport.AuthMethod
	if gitSshPrivateFilename != "" && common.CheckFileExists(gitSshPrivateFilename) {
		auth, err = ssh.NewPublicKeysFromFile(gitUsername, gitSshPrivateFilename, gitPassword)
		common.CheckIfError(err)
	} else {
		auth = &http.BasicAuth{
			Username: gitUsername,
			Password: gitPassword,
		}
	}

	// If repossitory does not exists, clone it
	if !common.CheckFileExists(filepath.Join(workdir, ".git")) {
		// Clone repository
		repository, err = git.PlainClone(
			workdir,
			false,
			&git.CloneOptions{
				URL:               gitUrl,
				RecurseSubmodules: git.DefaultSubmoduleRecursionDepth,
				SingleBranch:      false,
				Auth:              auth,
			},
		)
		common.CheckIfError(err)
	} else {
		// Open repository
		if repository == nil {
			repository, err = git.PlainOpen(workdir)
			common.CheckIfError(err)
		}
	}

	// Open worktree
	worktree, err := repository.Worktree()
	common.CheckIfError(err)

	// Checkout default branch
	err = worktree.Checkout(&git.CheckoutOptions{
		Branch: plumbing.NewBranchReferenceName(gitBranchFrom),
	})
	common.CheckIfError(err)

	// Pull changes
	err = worktree.Pull(&git.PullOptions{
		RemoteName: git.DefaultRemoteName,
		Auth:       auth,
	})
	// Ignore "already up-to-date"
	if !errors.Is(err, git.NoErrAlreadyUpToDate) {
		common.CheckIfError(err)
	}

	// For each dependency
	dependencies := []dependency.Dependency{
		&containerd.DependencyContainerd{},
		&helm.DependencyHelm{},
		&kubecmd.DependencyKubecmd{},
		&kubectx.DependencyKubectx{},
		&nerdctl.DependencyNerdctl{},
	}

	for _, dependency := range dependencies {
		// Fetch commited dependency version
		commitedVersion, err := dependency.FetchCommitedVersion(workdir)
		common.CheckIfError(err)

		// Fetch latest online dependency version
		latestVersion, err := dependency.FetchLatestVersion()
		common.CheckIfError(err)

		// Continue if latest online dependency version is not newest than commited
		oldVersion, err := version.NewVersion(commitedVersion)
		common.CheckIfError(err)
		newVersion, err := version.NewVersion(latestVersion)
		common.CheckIfError(err)
		if newVersion.LessThanOrEqual(oldVersion) {
			continue
		}

		// Create new branch references
		newBranchName := fmt.Sprintf("%s%s-%s", gitNewBranchPrefix, dependency.Name(), newVersion)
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
				continue
			}
		}

		// Create a new branch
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
		err = dependency.SetVersion(workdir, latestVersion)
		common.CheckIfError(err)

		// Commit changes
		for _, file := range dependency.Files() {
			_, err = worktree.Add(file)
			common.CheckIfError(err)
		}
		commitMessage := fmt.Sprintf(gitCommitMessage, dependency.Name(), latestVersion)
		opts := &git.CommitOptions{
			Author: &object.Signature{
				Name:  gitAuthorName,
				Email: gitAuthorEmail,
				When:  time.Now(),
			},
		}
		// Sign commit
		signKey := commitSignKey(gitKeyringFilename, gitKeyringPassphrase)
		if signKey != nil {
			opts.SignKey = signKey
		}
		objHash, err := worktree.Commit(commitMessage, opts)
		common.CheckIfError(err)
		_, err = repository.CommitObject(objHash)
		common.CheckIfError(err)

		// Push to remote repository
		err = repository.Push(&git.PushOptions{
			RemoteName: git.DefaultRemoteName,
			Auth:       auth,
		})
		common.CheckIfError(err)

		// Pull request

		switch pullRequestType {
		case "gitea":
			pullRequestGitea(
				pullRequestEndpoint,
				gitUsername,
				gitPassword,
				gitUrl,
				gitBranchFrom,
				newBranchName,
				commitMessage,
			)
		}

	}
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
	err = g.CreatePullRequest(owner, repo, body)
	common.CheckIfError(err)
}
