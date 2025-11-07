package config

import "os"

type Environment string

const (
	EnvProduction  Environment = "production"
	EnvDevelopment Environment = "development"
	EnvStaging     Environment = "staging"
)

func Detect() Environment {
	env := os.Getenv("APP_ENV")

	switch env {
	case "production", "prod":
		return EnvProduction
	case "staging", "stage":
		return EnvStaging
	default:
		return EnvDevelopment
	}
}

func (e Environment) IsProduction() bool {
	return e == EnvProduction
}

func (e Environment) IsDevelopment() bool {
	return e == EnvDevelopment
}

func (e Environment) IsStaging() bool {
	return e == EnvStaging
}



