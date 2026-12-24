package version

import "runtime/debug"

var (
	// Set via: -ldflags "-X gitlab.com/bvgm/media-server/internal/version.Version=v1.2.3"
	Version   = ""
	Commit    = ""
	BuildDate = ""
)

// Get returns the build version. Priority: ldflags Version, VCS build info, "dev".
func Get() string {
	if Version != "" {
		return Version
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		var rev, modified string
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
			case "vcs.modified":
				modified = s.Value
			}
		}
		if rev != "" {
			v := rev
			if len(v) > 12 {
				v = v[:12]
			}
			if modified == "true" {
				v += "-dirty"
			}
			return "dev-" + v
		}
		if bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			return bi.Main.Version
		}
	}
	return "dev"
}

// Effective returns build version, falling back to configured version for legacy setups.
func Effective(configVersion string) string {
	v := Get()
	if v == "dev" && configVersion != "" {
		return configVersion
	}
	return v
}
