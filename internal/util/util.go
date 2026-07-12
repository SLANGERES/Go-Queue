package util

import "fmt"

// Queue metadata (Hash)
func GenerateQueueMetaKey(queueName, userID string) string {
	return fmt.Sprintf("queue:%s:%s:meta", userID, queueName)
}

// Queue messages (List)
func GenerateQueueMessageKey(queueName, userID string) string {
	return fmt.Sprintf("queue:%s:%s:messages", userID, queueName)
}

// Dead Letter Queue (List)
func GenerateQueueDLQKey(queueName, userID string) string {
	return fmt.Sprintf("queue:%s:%s:dlq", userID, queueName)
}