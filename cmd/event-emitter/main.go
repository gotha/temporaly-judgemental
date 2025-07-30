package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/go-faker/faker/v4"
	"github.com/segmentio/kafka-go"
)

var (
	kafkaAddr  = "localhost:9092"
	kafkaTopic = "MyTopic"
)

func init() {
	if v := os.Getenv("KAFKA_ADDR"); v != "" {
		kafkaAddr = v
	}
	if v := os.Getenv("KAFKA_TOPIC"); v != "" {
		kafkaTopic = v
	}
}

func main() {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(kafkaAddr),
		Topic:    kafkaTopic,
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	message := map[string]string{
		"sentence1": faker.Sentence(),
		"sentence2": faker.Sentence(),
	}
	messageBytes, _ := json.Marshal(message)

	err := writer.WriteMessages(context.Background(),
		kafka.Message{
			Value: messageBytes,
		},
	)
	if err != nil {
		log.Fatal("failed to write message:", err)
	}

	log.Println("Message sent successfully")
}
