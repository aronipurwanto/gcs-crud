package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	GoogleCloudService GoogleCloudService `yaml:"google_cloud_service"`
}

type GoogleCloudService struct {
	ProjectID        string `yaml:"project_id"`
	BucketName       string `yaml:"bucket_name"`
	CredentialsEmail string `yaml:"credentials_email"`
}

func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
