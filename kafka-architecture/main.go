package main

import (
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
)

// KafkaProducer demonstrates basic Kafka producer functionality
type KafkaProducer struct {
	producer sarama.SyncProducer
}

// KafkaConsumer demonstrates basic Kafka consumer functionality
type KafkaConsumer struct {
	consumer sarama.Consumer
}

// NewProducer creates a new Kafka producer
func NewProducer(brokers []string) (*KafkaProducer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, err
	}

	return &KafkaProducer{producer: producer}, nil
}

// SendMessage sends a message to specified topic
func (kp *KafkaProducer) SendMessage(topic, key, value string) error {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.StringEncoder(value),
	}

	partition, offset, err := kp.producer.SendMessage(msg)
	if err != nil {
		return err
	}

	fmt.Printf("Message sent to partition %d at offset %d\n", partition, offset)
	return nil
}

// NewConsumer creates a new Kafka consumer
func NewConsumer(brokers []string) (*KafkaConsumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true

	consumer, err := sarama.NewConsumer(brokers, config)
	if err != nil {
		return nil, err
	}

	return &KafkaConsumer{consumer: consumer}, nil
}

// ConsumeMessages consumes messages from specified topic and partition
func (kc *KafkaConsumer) ConsumeMessages(topic string, partition int32) error {
	partitionConsumer, err := kc.consumer.ConsumePartition(topic, partition, sarama.OffsetNewest)
	if err != nil {
		return err
	}
	defer partitionConsumer.Close()

	fmt.Printf("Consuming messages from topic: %s, partition: %d\n", topic, partition)

	for {
		select {
		case message := <-partitionConsumer.Messages():
			fmt.Printf("Received message: Key=%s, Value=%s, Offset=%d\n",
				string(message.Key), string(message.Value), message.Offset)
		case err := <-partitionConsumer.Errors():
			log.Printf("Error: %v\n", err)
		case <-time.After(5 * time.Second):
			fmt.Println("No new messages, stopping consumer...")
			return nil
		}
	}
}

// Close closes the producer
func (kp *KafkaProducer) Close() error {
	return kp.producer.Close()
}

// Close closes the consumer
func (kc *KafkaConsumer) Close() error {
	return kc.consumer.Close()
}

func main() {
	brokers := []string{"localhost:9092"}
	topic := "user-events"

	fmt.Println("=== Kafka Architecture Demo ===")

	// Create producer
	producer, err := NewProducer(brokers)
	if err != nil {
		log.Printf("Failed to create producer: %v", err)
		return
	}
	defer producer.Close()

	// Send sample messages
	messages := []struct {
		key   string
		value string
	}{
		{"user1", `{"userId":"user1","event":"login","timestamp":"2024-01-01T10:00:00Z"}`},
		{"user2", `{"userId":"user2","event":"purchase","amount":99.99,"timestamp":"2024-01-01T10:01:00Z"}`},
		{"user1", `{"userId":"user1","event":"logout","timestamp":"2024-01-01T10:30:00Z"}`},
	}

	fmt.Println("\n--- Producing Messages ---")
	for _, msg := range messages {
		err := producer.SendMessage(topic, msg.key, msg.value)
		if err != nil {
			log.Printf("Failed to send message: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Create consumer
	consumer, err := NewConsumer(brokers)
	if err != nil {
		log.Printf("Failed to create consumer: %v", err)
		return
	}
	defer consumer.Close()

	fmt.Println("\n--- Consuming Messages ---")
	err = consumer.ConsumeMessages(topic, 0)
	if err != nil {
		log.Printf("Failed to consume messages: %v", err)
	}

	fmt.Println("\n=== Demo Complete ===")
}