// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package model

// Risk is how loud/invasive a command is (SPEC §6.2). Zero value is invalid —
// every command MUST set one explicitly.
type Risk string

const (
	RiskPassive Risk = "passive"
	RiskNoisy   Risk = "noisy"
	RiskAttack  Risk = "attack"
)

// ValidRisk reports whether r is one of the fixed Risk values.
func ValidRisk(r Risk) bool {
	switch r {
	case RiskPassive, RiskNoisy, RiskAttack:
		return true
	default:
		return false
	}
}

// Tag is one of the fixed, multi-select labels a tool/command can carry.
type Tag string

const (
	TagReal     Tag = "real"
	TagBeginner Tag = "beginner"
	TagNoisy    Tag = "noisy"
	TagStealth  Tag = "stealth"
)

// ValidTag reports whether t is one of the fixed Tag values.
func ValidTag(t Tag) bool {
	switch t {
	case TagReal, TagBeginner, TagNoisy, TagStealth:
		return true
	default:
		return false
	}
}

// OS is a supported operating system (SPEC §6.3).
type OS string

const (
	OSLinux   OS = "linux"
	OSMacOS   OS = "macos"
	OSWindows OS = "windows"
)

// ValidOS reports whether o is one of the fixed OS values.
func ValidOS(o OS) bool {
	switch o {
	case OSLinux, OSMacOS, OSWindows:
		return true
	default:
		return false
	}
}

// InstallMethod is a package manager / install channel (SPEC §6.3).
type InstallMethod string

const (
	InstallApt    InstallMethod = "apt"
	InstallBrew   InstallMethod = "brew"
	InstallGo     InstallMethod = "go"
	InstallPip    InstallMethod = "pip"
	InstallPipx   InstallMethod = "pipx"
	InstallCargo  InstallMethod = "cargo"
	InstallNpm    InstallMethod = "npm"
	InstallDocker InstallMethod = "docker"
	InstallChoco  InstallMethod = "choco"
	InstallScoop  InstallMethod = "scoop"
	InstallWinget InstallMethod = "winget"
	InstallBinary InstallMethod = "binary"
	InstallSource InstallMethod = "source"
	InstallURL    InstallMethod = "url"
)

// ValidInstallMethod reports whether m is one of the fixed InstallMethod values.
func ValidInstallMethod(m InstallMethod) bool {
	switch m {
	case InstallApt, InstallBrew, InstallGo, InstallPip, InstallPipx, InstallCargo,
		InstallNpm, InstallDocker, InstallChoco, InstallScoop, InstallWinget,
		InstallBinary, InstallSource, InstallURL:
		return true
	default:
		return false
	}
}

// IconType is how a tool's icon is sourced (SPEC §10.6).
type IconType string

const (
	IconSimpleIcons IconType = "simpleicons"
	IconUpload      IconType = "upload"
	IconLetter      IconType = "letter"
	// IconCore is a curated icon shipped with ToolBook itself (embedded from
	// data/icons/<slug>.<ext>), unlike IconUpload which lives in the user's
	// own data directory and doesn't travel between installs.
	IconCore IconType = "core"
)

// ValidIconType reports whether t is one of the fixed IconType values.
func ValidIconType(t IconType) bool {
	switch t {
	case IconSimpleIcons, IconUpload, IconLetter, IconCore:
		return true
	default:
		return false
	}
}

// TargetKind is a kind of target a command's placeholders can bind to
// (SPEC §7.2).
type TargetKind string

const (
	TargetIP        TargetKind = "ip"
	TargetCIDR      TargetKind = "cidr"
	TargetDomain    TargetKind = "domain"
	TargetSubdomain TargetKind = "subdomain"
	TargetURL       TargetKind = "url"
	TargetFile      TargetKind = "file"
)

// ValidTargetKind reports whether k is one of the fixed TargetKind values.
func ValidTargetKind(k TargetKind) bool {
	switch k {
	case TargetIP, TargetCIDR, TargetDomain, TargetSubdomain, TargetURL, TargetFile:
		return true
	default:
		return false
	}
}
