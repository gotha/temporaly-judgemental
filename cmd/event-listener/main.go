package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/segmentio/kafka-go"
)

var (
	kafkaAddr  = "localhost:9092"
	kafkaTopic = "MyTopic"
	kafkaGroup = "pocEventListenerGroup"

	s3Endpoint = "http://localhost:9000"
	s3Bucket   = "mybucket1"
)

func init() {
	if v := os.Getenv("KAFKA_ADDR"); v != "" {
		kafkaAddr = v
	}
	if v := os.Getenv("KAFKA_TOPIC"); v != "" {
		kafkaTopic = v
	}
	if v := os.Getenv("KAFKA_GROUP"); v != "" {
		kafkaGroup = v
	}

	if v := os.Getenv("S3_ENDPOINT"); v != "" {
		s3Endpoint = v
	}
	if v := os.Getenv("S3_BUCKET"); v != "" {
		s3Bucket = v
	}
}

func main() {
	s3Client, err := createS3Client()
	if err != nil {
		log.Fatalf("Failed to create S3 client: %v", err)
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{kafkaAddr},
		Topic:   kafkaTopic,
		GroupID: kafkaGroup,
	})

	defer r.Close()

	for {
		msg, err := r.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Error reading message: %v", err)
			continue
		}

		item := map[string]any{
			"key":       string(msg.Key),
			"value":     string(msg.Value),
			"partition": msg.Partition,
			"offset":    msg.Offset,
		}

		str, err := json.Marshal(item)
		if err != nil {
			log.Printf("Error marshaling message: %v", err)
			continue

		}

		// Upload to S3
		objectKey := fmt.Sprintf("messages/%d-%d-%d.json",
			msg.Partition, msg.Offset, time.Now().Unix())

		if err := uploadToS3(s3Client, objectKey, str); err != nil {
			log.Printf("Error uploading to S3: %v", err)
		} else {
			log.Printf("Uploaded message to S3: %s", objectKey)
		}

		fmt.Println(string(str))

	}
}

func createS3Client() (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			"admin123", "admin123", "",
		)),
		config.WithRegion("us-east-1"),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(s3Endpoint)
		o.UsePathStyle = true
	})

	return client, nil
}

func uploadToS3(client *s3.Client, key string, data []byte) error {
	_, err := client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket: aws.String(s3Bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader(data),
	})
	return err
}
