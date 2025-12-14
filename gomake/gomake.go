package gomake

type Command struct {
	Name       string
	Help       string
	Action     func(args []string) error
	Creates    string
	Dependency []string
}

type Commands []Command

func Shell(cmd ...string) func([]string) error {
	return func(arg []string) error {
		return nil
	}
}

func (c Commands) Run(args []string) error {
	return nil
}
