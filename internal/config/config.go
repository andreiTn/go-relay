package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseUrlAllAccounts    string
	DatabaseUrlCurrentAccount string
	ApiUrl                    string
	MqttUrl                   string
	DemoToken                 string
	WorkerPool                int
	S3Endpoint                string
	S3PublicEndpoint          string
	S3Bucket                  string
	MinioRootUser             string
	MinioRootPassword         string
	SMTPAddr                  string
	MailFrom                  string
	MailTo                    string
	PublicAPIURL              string
}

const (
	apiUrl            = ":8080"
	defaultWorkerPool = "4"
)

func Load() (Config, error) {
	databaseUrlAllAccounts := os.Getenv("DATABASE_URL_ALL_ACCOUNTS")
	if databaseUrlAllAccounts == "" {
		return Config{}, fmt.Errorf("missing DATABASE_URL_ALL_ACCOUNTS")
	}

	databaseUrlCurrentAccount := os.Getenv("DATABASE_URL_CURRENT_ACCOUNT")
	if databaseUrlCurrentAccount == "" {
		return Config{}, fmt.Errorf("missing DATABASE_URL_CURRENT_ACCOUNT")
	}

	mqttUrl := os.Getenv("MQTT_URL")
	if mqttUrl == "" {
		return Config{}, fmt.Errorf("missing MQTT_URL")
	}

	demoToken := os.Getenv("DEMO_TOKEN")
	if demoToken == "" {
		return Config{}, fmt.Errorf("missing DEMO_TOKEN")
	}

	s3Endpoint := os.Getenv("S3_ENDPOINT")
	if s3Endpoint == "" {
		return Config{}, fmt.Errorf("missing S3_ENDPOINT")
	}

	s3PublicEndpoint := os.Getenv("S3_PUBLIC_ENDPOINT")
	if s3PublicEndpoint == "" {
		return Config{}, fmt.Errorf("missing S3_PUBLIC_ENDPOINT")
	}

	s3Bucket := os.Getenv("S3_BUCKET")
	if s3Bucket == "" {
		return Config{}, fmt.Errorf("missing S3_BUCKET")
	}

	minioRootUser := os.Getenv("MINIO_ROOT_USER")
	if minioRootUser == "" {
		return Config{}, fmt.Errorf("missing MINIO_ROOT_USER")
	}

	minioRootPassword := os.Getenv("MINIO_ROOT_PASSWORD")
	if minioRootPassword == "" {
		return Config{}, fmt.Errorf("missing MINIO_ROOT_PASSWORD")
	}

	smtpAddr := os.Getenv("SMTP_ADDR")
	if smtpAddr == "" {
		return Config{}, fmt.Errorf("missing SMTP_ADDR")
	}
	mailFrom := os.Getenv("MAIL_FROM")
	if mailFrom == "" {
		return Config{}, fmt.Errorf("missing MAIL_FROM")
	}
	mailTo := os.Getenv("MAIL_TO")
	if mailTo == "" {
		return Config{}, fmt.Errorf("missing MAIL_TO")
	}
	publicAPIURL := os.Getenv("PUBLIC_API_URL")
	if publicAPIURL == "" {
		return Config{}, fmt.Errorf("missing PUBLIC_API_URL")
	}

	workerPool := os.Getenv("WORKER_POOL")
	if workerPool == "" {
		workerPool = defaultWorkerPool
	}

	wp, err := strconv.Atoi(workerPool)
	if err != nil {
		wp = 4
	}

	return Config{
		ApiUrl:                    apiUrl,
		DatabaseUrlAllAccounts:    databaseUrlAllAccounts,
		DatabaseUrlCurrentAccount: databaseUrlCurrentAccount,
		MqttUrl:                   mqttUrl,
		WorkerPool:                wp,
		DemoToken:                 demoToken,
		S3Endpoint:                s3Endpoint,
		S3PublicEndpoint:          s3PublicEndpoint,
		S3Bucket:                  s3Bucket,
		MinioRootUser:             minioRootUser,
		MinioRootPassword:         minioRootPassword,
		SMTPAddr:                  smtpAddr,
		MailFrom:                  mailFrom,
		MailTo:                    mailTo,
		PublicAPIURL:              publicAPIURL,
	}, nil
}
