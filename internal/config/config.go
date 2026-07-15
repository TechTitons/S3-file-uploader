package config

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
)

func LoadAWSConfig() aws.Config {

	cfg, err := awsConfig.LoadDefaultConfig(
		context.TODO(),
		awsConfig.WithRegion(os.Getenv("AWS_REGION")),
	)

	if err != nil {
		log.Fatalf("unable to load AWS config: %v", err)
	}

	return cfg
}
