package bot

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
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/cni"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/containerd"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/cri_tools"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/helm"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/k9s"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/kubecmd"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/kubectx"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/linuxrpi"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/linuxx8664"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/nerdctl"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/runc"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/stern"
	"github.com/jlsalvador/simplek8s-depupd/pkg/gitea"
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

func Update(params ParamsUpdate) {
	log.WithFields(log.Fields{
		"start":  "Update",
		"params": params,
	}).Debug()
	defer log.WithField("end", "Update").Debug()

	// Create workdir
	err := os.MkdirAll(params.Workdir, 0755)
	if err != nil {
		panic(err)
	}

	// Create `auth` by args
	var auth transport.AuthMethod
	if params.GitSshPrivateFilename != "" && common.IsPathExists(params.GitSshPrivateFilename) {
		auth, err = ssh.NewPublicKeysFromFile(params.GitUsername, params.GitSshPrivateFilename, params.GitPassword)
		if err != nil {
			panic(err)
		}
	} else {
		auth = &http.BasicAuth{
			Username: params.GitUsername,
			Password: params.GitPassword,
		}
	}

	// If repossitory does not exists, clone it
	var repository *git.Repository
	var worktree *git.Worktree
	if !common.IsPathExists(filepath.Join(params.Workdir, ".git")) {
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
				RecurseSubmodules: 0, // Do not clone submodules
				ReferenceName:     plumbing.NewBranchReferenceName(params.GitBranchFrom),
				SingleBranch:      false,
				Tags:              git.NoTags,
				URL:               params.GitUrl,
			},
		)
		if err != nil {
			panic(err)
		}

		// Open worktree
		worktree, err = repository.Worktree()
		if err != nil {
			panic(err)
		}
	} else {
		log.Infof("Repository already exists at %q", params.Workdir)

		// Open repository
		repository, err = git.PlainOpen(params.Workdir)
		if err != nil {
			panic(err)
		}

		// Open worktree
		worktree, err = repository.Worktree()
		if err != nil {
			panic(err)
		}

		// Fetch all branches
		log.Infof("Fetching from repository %q ...", params.GitUrl)
		err = repository.Fetch(&git.FetchOptions{
			Auth:      auth,
			Force:     true,
			RemoteURL: params.GitUrl,
			Tags:      git.NoTags,
		})
		// Ignore "already up-to-date"
		if !errors.Is(err, git.NoErrAlreadyUpToDate) {
			if err != nil {
				panic(err)
			}
		}

		// Fetch latest commit from branch
		var ref *plumbing.Reference
		ref, err = repository.Reference(plumbing.NewRemoteReferenceName(git.DefaultRemoteName, params.GitBranchFrom), true)
		if err != nil {
			panic(err)
		}
		hash := ref.Hash()

		// Reset Hard current worktree
		log.Infof("Hard-resetting to the commit %s that refers to %q ...", hash, ref.Name())
		err = worktree.Reset(&git.ResetOptions{
			Commit: hash,
			Mode:   git.HardReset,
		})
		if err != nil {
			panic(err)
		}
	}

	// For each dependency
	dependencies := []dependency.Dependency{
		&linuxx8664.DependencyLinux{},
		&linuxrpi.DependencyLinux{},
		&containerd.DependencyContainerd{},
		&runc.DependencyRunc{},
		&cri_tools.DependencyCriTools{},
		&cni.DependencyCni{},
		&helm.DependencyHelm{},
		&k9s.DependencyK9s{},
		&kubecmd.DependencyKubecmd{},
		&kubectx.DependencyKubectx{},
		&nerdctl.DependencyNerdctl{},
		&stern.DependencyStern{},
	}

	for _, d := range dependencies {
		dn := d.Name()
		log.Infof("Checking dependency %q ...", dn)

		// Skip dependency if latest online dependency version is not newest than committed
		updateAvailable, currentVersion, newVersion, err := d.IsUpdateAvailable(dependency.Params{
			Workdir:     params.Workdir,
			GithubToken: params.ApiGithubToken,
		})
		if err != nil {
			panic(err)
		}
		if !updateAvailable {
			log.Infof(
				"%q: update is NOT available, committed version %q, new version %q, skipping ...",
				dn,
				currentVersion,
				newVersion,
			)
			continue
		}
		log.Infof(
			"%q: update IS available, committed version %q, new version %q",
			dn,
			currentVersion,
			newVersion,
		)

		var destinationBranchName string
		if params.GitBranchTo != "" {
			destinationBranchName = params.GitBranchTo
		} else {
			destinationBranchName = fmt.Sprintf("%s%s-%s", params.GitNewBranchPrefix, dn, newVersion)
		}

		commitMessage := fmt.Sprintf(d.GetCommitMessageFormat(), newVersion)

		commitAlreadyExist, err := switchToBranch(destinationBranchName, commitMessage, repository, worktree)
		if err != nil {
			panic(err)
		}
		if commitAlreadyExist {
			continue
		}

		// Set new dependency version
		err = d.SetVersion(params.Workdir, newVersion)
		if err != nil {
			panic(err)
		}

		// Commit changes
		log.Infof("Committing changes for files %q ...", d.Files())
		for _, file := range d.Files() {
			_, err = worktree.Add(file)
			if err != nil {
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

		// Sign commit
		signKey := commitSignKey(
			params.GitKeyringFilename,
			params.GitKeyringPassphrase,
			params.GitKeyringKeyId,
		)
		if signKey != nil {
			log.Infof("Signing commit with keyring %q ...", params.GitKeyringFilename)
			opts.SignKey = signKey
		}
		objHash, err := worktree.Commit(commitMessage, opts)
		if err != nil {
			panic(err)
		}
		_, err = repository.CommitObject(objHash)
		if err != nil {
			panic(err)
		}

		// Push to remote repository
		if params.GitDoNotPush {
			log.Infoln("Skipping git push because args")
		} else {
			log.Infof("Pushing to repository %q ...", params.GitUrl)
			err = repository.Push(&git.PushOptions{
				RemoteName: git.DefaultRemoteName,
				Auth:       auth,
			})
			if err != nil {
				panic(err)
			}
		}

		// Pull request
		switch params.PullRequestType {
		case "gitea":
			log.Infof(
				"Creating Pull Request for Gitea at %q for branch %q ...",
				params.PullRequestEndpoint,
				destinationBranchName,
			)
			pullRequestGitea(
				params.PullRequestEndpoint,
				params.GitUsername,
				params.GitPassword,
				params.GitUrl,
				params.GitBranchFrom,
				destinationBranchName,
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
