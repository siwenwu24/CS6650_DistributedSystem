package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var s3Client *s3.Client

func init() {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("us-west-2"))
	if err != nil {
		log.Fatalf("unable to load SDK config: %v", err)
	}
	s3Client = s3.NewFromConfig(cfg)
}

// GET /reduce?bucket=BUCKET&keys=results/chunk_0.json,results/chunk_1.json,results/chunk_2.json
// Reads all mapper results, merges counts, saves final result.
func reduceHandler(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	keysStr := r.URL.Query().Get("keys")
	if bucket == "" || keysStr == "" {
		http.Error(w, "missing bucket or keys", http.StatusBadRequest)
		return
	}

	keys := strings.Split(keysStr, ",")
	finalCounts := make(map[string]int)

	for _, key := range keys {
		out, err := s3Client.GetObject(context.TODO(), &s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(strings.TrimSpace(key)),
		})
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to get %s: %v", key, err), http.StatusInternalServerError)
			return
		}
		data, err := io.ReadAll(out.Body)
		out.Body.Close()
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to read %s: %v", key, err), http.StatusInternalServerError)
			return
		}

		var counts map[string]int
		if err := json.Unmarshal(data, &counts); err != nil {
			http.Error(w, fmt.Sprintf("failed to parse %s: %v", key, err), http.StatusInternalServerError)
			return
		}

		for word, count := range counts {
			finalCounts[word] += count
		}
	}

	// Save final result
	resultJSON, _ := json.MarshalIndent(finalCounts, "", "  ")
	finalKey := "results/final_counts.json"

	_, err := s3Client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(finalKey),
		Body:   strings.NewReader(string(resultJSON)),
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to upload final result: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"bucket":      bucket,
		"final_key":   finalKey,
		"total_words": len(finalCounts),
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/reduce", reduceHandler)
	log.Printf("Reducer listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
