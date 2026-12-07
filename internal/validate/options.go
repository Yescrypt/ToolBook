// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import "github.com/Yescrypt/ToolBook/ci"

// DefaultOptions loads AllowedDomains and Forbidden from the embedded
// ci/allowed-domains.txt and ci/forbidden-patterns.txt (SPEC §15.3). Both
// `toolbook validate` and the live API's write handlers use this, so a
// running server never depends on a ci/ directory existing on disk next
// to the binary.
func DefaultOptions() (Options, error) {
	var opts Options

	f, err := ci.FS.Open("allowed-domains.txt")
	if err != nil {
		return opts, err
	}
	defer func() { _ = f.Close() }()
	if opts.AllowedDomains, err = LoadAllowedDomains(f); err != nil {
		return opts, err
	}

	f2, err := ci.FS.Open("forbidden-patterns.txt")
	if err != nil {
		return opts, err
	}
	defer func() { _ = f2.Close() }()
	if opts.Forbidden, err = LoadForbiddenPatterns(f2); err != nil {
		return opts, err
	}

	return opts, nil
}
