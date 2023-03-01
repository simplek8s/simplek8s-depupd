package simplek8sbotdepupd

type Dependency struct {
}

func (d *Dependency) Name() string {
	panic("unimplemented")
}

func (d *Dependency) FetchCommitedVersion(workdir string) (string, error) {
	panic("unimplemented")
}

func (d *Dependency) FetchLatestVersion() (string, error) {
	panic("unimplemented")
}

func (d *Dependency) SetVersion(workdir string, version string) error {
	panic("unimplemented")
}

func (d *Dependency) Files() []string {
	panic("unimplemented")
}

// TODO
var Dependencies []Dependency = []Dependency{}
