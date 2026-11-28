// Package config helps translate the yaml file to docker
package config

type Config struct {
	Project   ProjectConfig   `yaml:"project"`
	Compose   ComposeConfig   `yaml:"compose"`
	Docker    DockerConfig    `yaml:"docker"`
	Metadata  MetadataConfig  `yaml:"metadata"`
	Database  DatabaseConfig  `yaml:"database"`
	Storage   StorageConfig   `yaml:"storage"`
	Liquibase LiquibaseConfig `yaml:"liquibase"`
	Etl       EtlConfig       `yaml:"etl"`
	OpenBao   OpenBaoConfig   `yaml:"openbao"`
	Secrets   SecretsConfig   `yaml:"secrets"`
}

type ProjectConfig struct {
	Name        string `yaml:"name"`
	Environment string `yaml:"environment"`
}

type ComposeConfig struct {
	File string `yaml:"file"`
}

type DockerConfig struct {
	Project string `yaml:"project"`
}

type MetadataConfig struct {
	Engine string `yaml:"engine"`
	Image  string `yaml:"image"`
	User   string `yaml:"user"`
	Host   string `yaml:"host"`
	Pass   string `yaml:"pass"`
	Name   string `yaml:"name"`
	Port   int    `yaml:"port"`
}

type DatabaseConfig struct {
	Engine string `yaml:"engine"`
	Image  string `yaml:"image"`
	User   string `yaml:"user"`
	Host   string `yaml:"host"`
	Pass   string `yaml:"pass"`
	Port   int    `yaml:"port"`
	Name   string `yaml:"name"`
}

type StorageConfig struct {
	Image       string `yaml:"image"`
	User        string `yaml:"user"`
	Pass        string `yaml:"pass"`
	APIPort     int    `yaml:"api_port"`
	WebPort     int    `yaml:"web_port"`
	Container   string `yaml:"container"`
	Command     string `yaml:"command"`
	StorageData string `yaml:"storage"`
}

type LiquibaseConfig struct {
	Image      string `yaml:"image"`
	Name       string `yaml:"name"`
	WorkingDir string `yaml:"working_dir"`
	Changelog  string `yaml:"changelog"`
	Properties string `yaml:"properties"`
	Dependency string `yaml:"dependency"`
	Lib        string `yaml:"lib"`
}

type EtlConfig struct {
	Image string `yaml:"image"`
	Tag   string `yaml:"tag"`
}

type OpenBaoConfig struct {
	Enabled   bool   `yaml:"enabled"`
	Image     string `yaml:"image"`
	Container string `yaml:"container"`
	Host      string `yaml:"host"`
	Port      int    `yaml:"port"`
	Data      string `yaml:"data"`
	Mount     string `yaml:"mount"`

	// Optional API address, e.g. https://openbao.example.com:8200
	// If empty, Host and Port are used.
	Address string `yaml:"address"`
	TLS     bool   `yaml:"tls"`

	AppRole   string   `yaml:"approle"`
	Policy    string   `yaml:"policy"`
	ReadPaths []string `yaml:"read_paths"`
}

type SecretsConfig struct {
	Provider string                       `yaml:"provider"`
	VaultURL string                       `yaml:"vault_url"`
	Values   map[string]map[string]string `yaml:"values"`
}
