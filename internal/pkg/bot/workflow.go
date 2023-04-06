package bot

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/hashicorp/go-version"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency/kubecmd"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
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
	err := os.MkdirAll(workdir, 0644)
	common.CheckIfError(err)

	var repository *git.Repository

	// If repossitory does not exists, clone it
	if !common.CheckFileExists(filepath.Join(workdir, ".git")) {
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

		// Clone repository
		repository, err = git.PlainClone(
			workdir,
			false,
			&git.CloneOptions{
				URL:               gitUrl,
				RecurseSubmodules: git.DefaultSubmoduleRecursionDepth,
				Depth:             1,
				ReferenceName:     plumbing.NewBranchReferenceName(gitBranchFrom),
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
		Branch: plumbing.ReferenceName(gitBranchFrom),
	})
	common.CheckIfError(err)

	// Pull changes
	err = worktree.Pull(&git.PullOptions{RemoteName: git.DefaultRemoteName})
	common.CheckIfError(err)

	// For each dependency
	dependencies := []dependency.Dependency{
		&kubecmd.DependencyKubecmd{},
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

		// Create a new branch
		// Exit if new branch already exists
		newBranchName := gitNewBranchPrefix + dependency.Name()
		err = repository.CreateBranch(&config.Branch{
			Name: newBranchName,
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
		})
		common.CheckIfError(err)

		//TODO Create the Pull Request
	}
}
