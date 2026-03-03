package agents

import (
	"fmt"
	"time"
)

func DebateAgent(topic string, out chan<- string) {
	time.Sleep(2 * time.Second) // Simulate processing
	out <- fmt.Sprintf("Challenged 2 primary assumptions regarding scalability in '%s'.", topic)
}
