package depupd

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/simplek8s/simplek8s-init/pkg/common"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/cni"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/containerd"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/cri_tools"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/helm"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/k9s"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/kubectl"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/kubectx"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/linuxrpi"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/linuxx8664"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/moby"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/nerdctl"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/nodectl"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/runc"
	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency/stern"
	"github.com/simplek8s/simplek8s-depupd/pkg/gitea"
	"github.com/simplek8s/simplek8s-depupd/pkg/ntfy"
	log "github.com/sirupsen/logrus"
)

func findEntityByKeyId(entityList openpgp.EntityList, keyId string) *openpgp.Entity {
	if len(entityList) == 0 {
		return nil
	}

	if keyId == "" {
		return entityList[0]
	}

	keyId = strings.ToLower(keyId)

	for _, k := range entityList {
		id := strings.ToLower(k.PrimaryKey.KeyIdString())
		if id == keyId {
			return k
		}

		for _, sk := range k.Subkeys {
			id := strings.ToLower(sk.PublicKey.KeyIdString())
			if id == keyId {
				return k
			}
		}
	}

	return nil
}

func decryptAllPrivateKeys(e openpgp.Entity, passphrase []byte) error {
	oneIsOk := false

	err := e.PrivateKey.Decrypt(passphrase)
	if err == nil {
		oneIsOk = true
	}

	for _, sk := range e.Subkeys {
		err := sk.PrivateKey.Decrypt(passphrase)
		if err == nil {
			oneIsOk = true
		}
	}

	if !oneIsOk {
		return errors.New("can not decrypt anything, maybe the passphrase is incorrect")
	}

	return nil
}

func commitSignKey(
	keyringFilename string,
	keyringPassphrase string,
	keyringKeyId string,
) *openpgp.Entity {
	if keyringFilename != "" && common.IsPathExists(keyringFilename) {
		f, err := os.OpenFile(keyringFilename, os.O_RDONLY, 0644)
		if err != nil {
			panic(err)
		}

		el, err := openpgp.ReadArmoredKeyRing(f)
		if err != nil {
			panic(err)
		}

		key := findEntityByKeyId(el, keyringKeyId)
		if key == nil {
			return nil
		}

		if keyringPassphrase != "" {
			err = decryptAllPrivateKeys(*key, []byte(keyringPassphrase))
			if err != nil {
				panic(err)
			}
		}

		return key
	}
	return nil
}

type ParamsUpdate struct {
	Workdir               string
	GitDoNotPush          bool
	GitUrl                string
	GitBranchFrom         string
	GitBranchTo           string
	GitUsername           string
	GitSshPrivateFilename string
	GitPassword           string
	GitNewBranchPrefix    string
	GitKeyringFilename    string
	GitKeyringPassphrase  string
	GitKeyringKeyId       string
	GitAuthorName         string
	GitAuthorEmail        string
	PullRequestType       string
	PullRequestEndpoint   string
	// Optional. If provided, send notifycation through ntfy.sh.
	NtfyClick    string
	NtfyIcon     string
	NtfyPriority string
	NtfyTags     string
	NtfyUrl      string
	// Optional. Authenticated requests get a higher rate limit.
	ApiGithubToken string
}

func switchToBranch(
	destinationBranchName string,
	commitMessage string,
	repository *git.Repository,
	worktree *git.Worktree,
) (
	commitAlreadyExist bool,
	err error,
) {
	// Branch git references
	destinationBranch := plumbing.NewBranchReferenceName(destinationBranchName)
	newBranchRemoteReference := plumbing.NewRemoteReferenceName(git.DefaultRemoteName, destinationBranchName)

	// Fetch all repository branches
	branchIter, err := repository.References()
	if err != nil {
		panic(err)
	}
	defer branchIter.Close()

	// Get reference from destinationBranchName
	var ref *plumbing.Reference
	err = branchIter.ForEach(func(r *plumbing.Reference) error {
		if r.Name() == newBranchRemoteReference {
			ref = r
		}
		return nil
	})

	// Create a new branch if destinationBranchName does not exist
	create := ref == nil
	if create {
		log.Infof("Creating new branch %q\n", destinationBranchName)
		headRef, err := repository.Head()
		if err != nil {
			panic(err)
		}
		ref = plumbing.NewHashReference(destinationBranch, headRef.Hash())
		err = repository.Storer.SetReference(ref)
		if err != nil {
			panic(err)
		}
	} else {
		log.Infof("Committing to branch %q\n", destinationBranchName)
	}

	// Skip if there is the same commit message already in the branch
	commitIter, err := repository.Log(&git.LogOptions{
		From: ref.Hash(),
		All:  true,
	})
	if err != nil {
		panic(err)
	}
	defer commitIter.Close()
	for {
		var commit *object.Commit
		commit, err = commitIter.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			panic(err)
		}

		if commit.Message == commitMessage {
			commitAlreadyExist = true
			return
		}
	}

	// Change worktree to the new branch
	err = worktree.Checkout(&git.CheckoutOptions{
		Create: create,
		Branch: plumbing.ReferenceName(destinationBranch),
		Keep:   false,
		Force:  true,
	})
	if err != nil {
		panic(err)
	}

	return
}

// getAuth creates `auth` by args.
func getAuth(params ParamsUpdate) transport.AuthMethod {
	if params.GitSshPrivateFilename != "" && common.IsPathExists(params.GitSshPrivateFilename) {
		auth, err := ssh.NewPublicKeysFromFile(params.GitUsername, params.GitSshPrivateFilename, params.GitPassword)
		if err != nil {
			panic(err)
		}
		return auth
	}

	return &http.BasicAuth{
		Username: params.GitUsername,
		Password: params.GitPassword,
	}
}

// openOrCloneRepository open, or clone a repository if it does not exists.
func openOrCloneRepository(params ParamsUpdate, auth transport.AuthMethod) (*git.Repository, *git.Worktree) {
	var repo *git.Repository
	var wt *git.Worktree
	var err error

	repoPath := filepath.Join(params.Workdir, ".git")

	if !common.IsPathExists(repoPath) {
		log.Infof(
			"Cloning repository %q for branch %q at %q ...",
			params.GitUrl,
			params.GitBranchFrom,
			params.Workdir,
		)

		repo, err = git.PlainClone(
			params.Workdir,
			false,
			&git.CloneOptions{
				Auth:              auth,
				RecurseSubmodules: 0,
				ReferenceName:     plumbing.NewBranchReferenceName(params.GitBranchFrom),
				SingleBranch:      false,
				Tags:              git.NoTags,
				URL:               params.GitUrl,
			},
		)
		if err != nil {
			panic(err)
		}

		wt, err = repo.Worktree()
		if err != nil {
			panic(err)
		}

		return repo, wt
	}

	// Repository exists, open it.
	log.Infof("Opening repository at %q", params.Workdir)

	repo, err = git.PlainOpen(params.Workdir)
	if err != nil {
		panic(err)
	}

	wt, err = repo.Worktree()
	if err != nil {
		panic(err)
	}

	// Fetch latest
	err = repo.Fetch(&git.FetchOptions{
		Auth:      auth,
		Force:     true,
		RemoteURL: params.GitUrl,
		Tags:      git.NoTags,
	})
	// Ignore "already up-to-date" error.
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		panic(err)
	}

	// Hard reset
	ref, err := repo.Reference(plumbing.NewRemoteReferenceName(git.DefaultRemoteName, params.GitBranchFrom), true)
	if err != nil {
		panic(err)
	}

	hash := ref.Hash()
	log.Infof("Hard reset to %s (%s) ...", hash, ref.Name())

	err = wt.Reset(&git.ResetOptions{
		Commit: hash,
		Mode:   git.HardReset,
	})
	if err != nil {
		panic(err)
	}

	return repo, wt
}

func commitChanges(d dependency.Dependency, wt *git.Worktree, params ParamsUpdate, branch string, commitMsg string, repo *git.Repository, auth transport.AuthMethod) {
	log.Infof("Committing changes for files %q ...", d.Files())

	for _, f := range d.Files() {
		if _, err := wt.Add(f); err != nil {
			panic(err)
		}
	}

	opts := &git.CommitOptions{
		Author: &object.Signature{
			Name:  params.GitAuthorName,
			Email: params.GitAuthorEmail,
			When:  time.Now(),
		},
	}

	signKey := commitSignKey(
		params.GitKeyringFilename,
		params.GitKeyringPassphrase,
		params.GitKeyringKeyId,
	)
	if signKey != nil {
		log.Infof("Signing commit with keyring %q ...", params.GitKeyringFilename)
		opts.SignKey = signKey
	}

	hash, err := wt.Commit(commitMsg, opts)
	if err != nil {
		panic(err)
	}

	_, err = repo.CommitObject(hash)
	if err != nil {
		panic(err)
	}

	if !params.GitDoNotPush {
		log.Infof("Pushing to %q ...", params.GitUrl)
		err = repo.Push(&git.PushOptions{
			RemoteName: git.DefaultRemoteName,
			Auth:       auth,
		})
		if err != nil {
			panic(err)
		}
	}

	if params.NtfyUrl != "" {
		ntfy.SendNotification(
			params.NtfyUrl,
			strings.NewReader(commitMsg),
			&ntfy.Options{
				Click:    params.NtfyClick,
				Icon:     params.NtfyIcon,
				Priority: params.NtfyPriority,
				Tags:     params.NtfyTags,
			})
	}

	if params.PullRequestType == "gitea" {
		log.Infof(
			"Creating Pull Request for Gitea at %q for branch %q ...",
			params.PullRequestEndpoint,
			branch,
		)
		pullRequestGitea(
			params.PullRequestEndpoint,
			params.GitUsername,
			params.GitPassword,
			params.GitUrl,
			params.GitBranchFrom,
			branch,
			commitMsg,
		)
	}
}

func processDependency(
	d dependency.Dependency,
	params ParamsUpdate,
	repo *git.Repository,
	wt *git.Worktree,
	auth transport.AuthMethod,
) {
	name := d.Name()
	log.Infof("Checking dependency %q ...", name)

	// Skip dependency if latest online dependency version is not newest than committed
	updateAvailable, currentVersion, newVersion, err := d.IsUpdateAvailable(dependency.Params{
		Workdir:     params.Workdir,
		GithubToken: params.ApiGithubToken,
	})
	if err != nil {
		panic(err)
	}
	if !updateAvailable {
		log.Infof("%q: no update (%s -> %s)", name, currentVersion, newVersion)
		return
	}
	log.Infof("%q: update available (%s -> %s)", name, currentVersion, newVersion)

	// Resolve the checksums of the new version before touching the worktree: the
	// wrappers pin them, and an upstream checksum that can not be resolved must
	// abort before a branch is created.
	var checksums map[string]string
	if checksummed, ok := d.(dependency.Checksummed); ok {
		log.Infof("%q: fetching checksums for %s ...", name, newVersion)
		checksums, err = checksummed.FetchLatestChecksums(dependency.Params{
			Workdir:     params.Workdir,
			GithubToken: params.ApiGithubToken,
		}, newVersion)
		if err != nil {
			panic(err)
		}
	}

	branch := params.GitBranchTo
	if branch == "" {
		branch = fmt.Sprintf("%s%s-%s", params.GitNewBranchPrefix, name, newVersion)
	}

	commitMsg := fmt.Sprintf(d.GetCommitMessageFormat(), newVersion)

	commitExists, err := switchToBranch(branch, commitMsg, repo, wt)
	if err != nil {
		panic(err)
	}
	if commitExists {
		return
	}

	err = d.SetVersion(params.Workdir, newVersion)
	if err != nil {
		panic(err)
	}

	if checksums != nil {
		log.Infof("%q: updating checksums ...", name)
		err = dependency.SetChecksums(params.Workdir, d.Files(), checksums)
		if err != nil {
			panic(err)
		}
	}

	commitChanges(d, wt, params, branch, commitMsg, repo, auth)
}

func Update(params ParamsUpdate) {
	log.WithFields(log.Fields{
		"start":  "Update",
		"params": params,
	}).Debug()
	defer log.WithField("end", "Update").Debug()

	// Create workdir
	if err := os.MkdirAll(params.Workdir, 0755); err != nil {
		panic(err)
	}

	auth := getAuth(params)

	repo, wt := openOrCloneRepository(params, auth)

	// For each dependency
	deps := []dependency.Dependency{
		&linuxx8664.DependencyLinux{},
		&linuxrpi.DependencyLinux{},
		&containerd.DependencyContainerd{},
		&runc.DependencyRunc{},
		&cri_tools.DependencyCriTools{},
		&cni.DependencyCni{},
		&helm.DependencyHelm{},
		&k9s.DependencyK9s{},
		&kubectl.DependencyKubectl{},
		&kubectx.DependencyKubectx{},
		&moby.DependencyMoby{},
		&nerdctl.DependencyNerdctl{},
		&nodectl.DependencyNodectl{},
		&stern.DependencyStern{},
	}

	for _, d := range deps {
		processDependency(d, params, repo, wt, auth)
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
	if err != nil {
		panic(err)
	}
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
	if err != nil {
		panic(err)
	}
}
