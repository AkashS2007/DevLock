package agents

import (
	"fmt"
	"time"
)

func ResearchAgent(topic string, out chan<- string) {
	time.Sleep(2 * time.Second) // Simulate processing
	out <- fmt.Sprintf("Discovered 12 recent papers and 3 datasets relating to '%s'.", topic)
}
