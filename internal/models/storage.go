package models

type Storage struct {
	StorageID   uint   `json:"storage_id"`
	StorageType string `json:"storage_type"`
	LocalPath   string `json:"local_path"`
	S3Endpoint  string `json:"s3_endpoint"`
	S3Region    string `json:"s3_region"`
	S3Bucket    string `json:"s3_bucket"`
	S3AccessKey string `json:"s3_access_key"`
	S3SecretKey string `json:"s3_secret_key"`
}
