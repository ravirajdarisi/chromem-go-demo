package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/philippgille/chromem-go"
)

func main() {
	fmt.Println("Hello ... ")

	ctx := context.Background()
	var emb chromem.EmbeddingFunc
	if ollama := os.Getenv(("OLLAMA_URL")); ollama != "" {
		emb = chromem.NewEmbeddingFuncOllama("nomic-embed-text", ollama)
	} 

	db := chromem.NewDB()
	coll, err := db.GetOrCreateCollection("service-logs", nil, emb)
	must(err)

	now := time.Now().UTC()

	// Sample service logs with timestamps
	logs := []chromem.Document{
		{
			ID:      "log-1",
			Content: "panic: nil pointer dereference in handler /pay at gateway service",
			Metadata: map[string]string{
				"service": "gateway",
				"level":   "error",
				"ts":      now.Add(-6 * time.Minute).Format(time.RFC3339),
			},
		},
		{
			ID:      "log-2",
			Content: "kafka consumer group rebalancing; partition 3 temporarily unassigned",
			Metadata: map[string]string{
				"service": "payments",
				"level":   "warn",
				"ts":      now.Add(-5 * time.Minute).Format(time.RFC3339),
			},
		},
		{
			ID:      "log-3",
			Content: "database timeout on SELECT in Postgres during high load",
			Metadata: map[string]string{
				"service": "payments",
				"level":   "error",
				"ts":      now.Add(-2 * time.Minute).Format(time.RFC3339),
			},
		},
		{
			ID:      "log-4",
			Content: "request latency increased after deployment; suspect Rayleigh-like spike",
			Metadata: map[string]string{
				"service": "gateway",
				"level":   "info",
				"ts":      now.Add(-1 * time.Minute).Format(time.RFC3339),
			},
		},
	}

	// Insert logs into the collection
	must(coll.AddDocuments(ctx, logs, runtime.NumCPU()))

	// Query for recent error logs in the service
	question := "show errors related to database timeouts or high load"
	results, err := coll.Query(ctx, question, 3, nil, nil)
	must(err)

	fmt.Println("=== Query:", question, "===")
	for i, r := range results {
		fmt.Printf("#%d  id=%s  sim=%.4f  service=%s  level=%s\n    %s\n",
			i+1, r.ID, r.Similarity, r.Metadata["service"], r.Metadata["level"], r.Content)
	}

	// exporting snapshot to a log file
	f, err := os.Create("chromem-logs.snapshot")
	must(err)
	defer f.Close()
	// Export snapshot to file with correct arguments
	must(db.ExportToFile("chromem-logs.snapshot", false, "", "service-logs"))

	fmt.Println("\nSnapshot written to chromem-logs.snapshot")

}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
