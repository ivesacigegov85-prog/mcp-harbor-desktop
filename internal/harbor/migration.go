package harbor

import "slices"

// MigrationPreview is produced locally. No imported program, absolute path or
// endpoint is touched during a preview, including Windows network paths.
type MigrationPreview struct {
	Migration
	Checks map[string][]string `json:"checks"`
}

func previewMigration(file Migration) MigrationPreview {
	result := MigrationPreview{Migration: file, Checks: map[string][]string{}}
	local := map[string]bool{}
	available := func(name string) bool {
		if v, ok := local[name]; ok {
			return v
		}
		_, err := locate(name)
		local[name] = err == nil
		return err == nil
	}
	for _, s := range file.Servers {
		var needs []string
		if len(s.missing()) > 0 {
			needs = append(needs, "missing")
		}
		if s.Package != nil {
			needs = append(needs, "reinstall")
			switch s.Package.Kind {
			case "npm":
				if !available("node") || !available("npm") {
					needs = append(needs, "dependency")
				}
			case "pypi":
				if !available("python3") && !available("python") {
					needs = append(needs, "dependency")
				}
			case "oci":
				if !available("docker") {
					needs = append(needs, "dependency")
				}
			}
		} else if s.Command != "" {
			if slices.Contains([]string{"node", "npm", "npx", "python", "python3", "uv", "uvx", "docker"}, s.Command) {
				if !available(s.Command) {
					needs = append(needs, "dependency")
				}
			} else {
				needs = append(needs, "reviewPath")
			}
		}
		if len(needs) > 0 {
			result.Checks[s.ID] = needs
		}
	}
	return result
}
