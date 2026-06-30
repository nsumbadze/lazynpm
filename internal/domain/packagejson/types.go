package packagejson

import "fmt"

// PackageConfig is the parsed representation of a package.json file.
type PackageConfig struct {
	// Sha is the sha256 of the package.json file.
	Sha                  []byte
	Name                 string
	Version              string
	License              string
	Description          string
	Homepage             string
	Main                 string
	Deprecated           bool
	Private              bool
	Files                []string
	Keywords             []string
	Os                   []string
	Cpu                  []string
	BundledDependencies  []string
	Scripts              map[string]string
	Directories          map[string]string
	Dependencies         map[string]string
	DevDependencies      map[string]string
	PeerDependencies     map[string]string
	OptionalDependencies map[string]string
	Engines              struct {
		Node string
		Npm  string
	}
	Repository   Repository
	Author       Author
	Contributors []Author
	Bugs         struct {
		Url string `json:"url"`
	}
}

// Author contains either a structured author object or a package.json single-line author value.
type Author struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Url   string `json:"url"`
	// SingleLine stores author fields provided as a string rather than an object.
	SingleLine string
}

func (a Author) ToString() string {
	if a.SingleLine != "" {
		return a.SingleLine
	}
	output := a.Name
	if a.Email != "" {
		output = fmt.Sprintf("%s <%s>", output, a.Email)
	}
	if a.Url != "" {
		output = fmt.Sprintf("%s (%s)", output, a.Url)
	}
	return output
}

// Repository contains either a structured repository object or a package.json string repository value.
type Repository struct {
	Type string `json:"type"`
	Url  string `json:"url"`
	// SingleLine stores repository fields provided as a string rather than an object.
	SingleLine string
}

func (r Repository) ToString() string {
	if r.SingleLine != "" {
		return r.SingleLine
	}
	return r.Url
}
