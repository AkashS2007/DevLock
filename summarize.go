package agents

import (
	"fmt"
	"time"
)

func SummarizeAgent(topic string, out chan<- string) {
	time.Sleep(2 * time.Second) // Simulate processing
	out <- fmt.Sprintf("Structured key findings into 4 core architectural patterns for '%s'.", topic)
}
