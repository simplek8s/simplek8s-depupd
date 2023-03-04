package dependency

type Dependency interface {
	Name() string
	FetchCommitedVersion(workdir string) (string, error)
	FetchLatestVersion() (string, error)
	SetVersion(workdir string, version string) error
	Files() []string
}

var Dependencies = []Dependency{
	&DependencyKubecmd{},
}
