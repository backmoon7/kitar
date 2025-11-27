package conf

type AWS struct {
Region          string `yaml:"region"`
AccessKeyID     string `yaml:"access_key_id"`
SecretAccessKey string `yaml:"secret_access_key"`
BucketName      string `yaml:"bucket_name"`
}
