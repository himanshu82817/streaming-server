package main

import (
	"log"
	"os"

	// Make sure these paths match your go.mod module name!
	"github.com/himanshu82817/streaming-server/internal/delivery"
	"github.com/himanshu82817/streaming-server/internal/ingest"
	"github.com/himanshu82817/streaming-server/internal/state"
	"github.com/himanshu82817/streaming-server/internal/webhook" // Import webhook
)

func main() {
	log.Println("Starting Streaming Server...")

	// 0. Configuration constants (In production, read these from ENV variables)
	const (
		rtmpAddr    = ":1935"
		httpAddr    = ":8080"
		hlsDir      = "./hls"
		webhookURL  = "http://localhost:3000/webhook" // Your Node.js endpoint
	)

	// Ensure HLS root directory exists
	os.MkdirAll(hlsDir, 0755)

	// 1. Initialize dependencies
	manager := state.NewManager()
	webhookClient := webhook.NewClient(webhookURL)

	// 2. Start HLS Delivery Server (Background Goroutine)
	go func() {
		log.Printf("Starting HTTP Delivery Server on %s serving %s...\n", httpAddr, hlsDir)
		if err := delivery.StartHTTPServer(httpAddr, hlsDir); err != nil {
			log.Fatalf("Delivery Server crashed: %v", err)
		}
	}()

	// 3. Start RTMP Ingest Server (Blocks main thread)
	// Pass the manager AND the webhook client
	log.Printf("Starting RTMP Ingest Server on %s...\n", rtmpAddr)
	if err := ingest.StartRTMPServer(rtmpAddr, manager, webhookClient); err != nil {
		log.Fatalf("Ingest Server crashed: %v", err)
	}
}