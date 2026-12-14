package devicetypes

import "fmt"

// LoadOptions selects the sources LoadAll reads hardware types from, on top of
// the types built into the binary.
type LoadOptions struct {
	// TypesDirs are local directories that hold hardware types.
	TypesDirs []string
	// TypesRepos are git repositories that hold hardware types.
	TypesRepos []string
	// ReposDir is the directory the repositories are cloned into, one
	// subdirectory for each. The caller chooses it: this package holds no
	// opinion on where an application keeps its files.
	ReposDir string
	// Clone clones a repository that has no clone in ReposDir yet.
	Clone bool
	// Pull updates an existing clone before loading it.
	Pull bool
}

// LoadAll loads hardware types from all configured sources in priority order:
//  1. Built-in (embedded) types — always loaded first.
//  2. Local directory types — loaded from each entry in opts.TypesDirs.
//  3. Remote git repo types — loaded from the clone each entry in
//     opts.TypesRepos has under opts.ReposDir.
//
// A repository is cloned only when opts.Clone is set and updated only when
// opts.Pull is set. Types registered first win; duplicates by slug are skipped.
func LoadAll(opts LoadOptions) error {
	// 1. Built-in types are always available
	if err := LoadEmbedded(); err != nil {
		return fmt.Errorf("loading embedded types: %w", err)
	}

	// 2. Optional local directories
	for _, dir := range opts.TypesDirs {
		if dir == "" {
			continue
		}
		if err := LoadFromDir(dir, "local:"+dir); err != nil {
			return fmt.Errorf("loading types from dir %s: %w", dir, err)
		}
	}

	// 3. Optional remote git repositories
	for _, repo := range opts.TypesRepos {
		if repo == "" {
			continue
		}
		if err := LoadFromGitRepo(repo, opts.ReposDir, opts.Clone, opts.Pull); err != nil {
			return fmt.Errorf("loading types from git %s: %w", repo, err)
		}
	}

	return nil
}
