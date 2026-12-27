package launcher

// Permission is what the sandbox of a launcher still has to give to it. Without it, the links of an
// instance lead nowhere inside of the sandbox, and the game stops when it finds one.
type Permission struct {
	Launcher Launcher
	Folder   string
	// Command gives it by hand. It is empty when nothing is missing.
	Command string
}

func (p Permission) IsMissing() bool { return p.Command != "" }

// MissingPermission asks only for the folder of the instances, so the backups and the settings of
// Elo stay out of the reach of the launcher.
func (m Manager) MissingPermission(chosen Launcher) Permission {
	return m.system.MissingPermission(chosen, m.home.InstancesDirectory())
}

// Grant looks again after it, because another rule of the system may still hide the folder.
func (m Manager) Grant(missing Permission) error {
	err := m.system.Grant(missing)
	if err == nil && !m.MissingPermission(missing.Launcher).IsMissing() {
		return nil
	}
	return missing.refused(err)
}

func (p Permission) refused(cause error) error {
	return HiddenInstancesError{Name: p.Launcher.Name, Command: p.Command, Cause: cause}
}

// Refused is for who may not change a permission, such as a script.
func (p Permission) Refused() error { return p.refused(nil) }
