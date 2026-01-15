// Package config responsible for parsing and structuring the configuration
package config

type (
	Config struct {
		Vars    Vars
		Regions []Region
	}
	Region struct {
		Name  string
		Lines []string
	}

	Vars map[string]string
)
