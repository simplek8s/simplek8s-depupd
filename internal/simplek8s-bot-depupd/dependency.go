package simplek8sbotdepupd

type Dependency struct {
}

func (d *Dependency) Name() string {

}

func (d *Dependency) FetchVersion(workdir string) (string, error) {

}

func (d *Dependency) FetchLatestVersion() (string, error) {

}

func (d *Dependency) SetVersion(workdir string, version string) error {

}

func (d *Dependency) Files() []string {

}

// TODO
var Dependencies []Dependency = []Dependency{}
