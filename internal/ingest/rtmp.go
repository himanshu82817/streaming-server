package ingest

import (
	"log"

	"github.com/himanshu82817/streaming-server/internal/state"
	"github.com/himanshu82817/streaming-server/internal/transcoder" // Import new package
	"github.com/himanshu82817/streaming-server/internal/webhook"    // Import new package
	"github.com/q191201771/lal/pkg/base"
	"github.com/q191201771/lal/pkg/logic"
)

// StreamHandler listens to events from the lal server.
type StreamHandler struct {
	manager       *state.Manager
	webhookClient *webhook.Client // Add webhook client to the handler
	rtmpAddr      string          // Store RTMP address for the transcoder
}

// OnPubStart triggers when a broadcaster connects.
func (h *StreamHandler) OnPubStart(info base.PubStartInfo) {
	streamID := info.StreamName
	log.Printf("Ingest: Stream '%s' went LIVE from %s\n", streamID, info.RemoteAddr)

	// 1. Start the FFmpeg transcoder process
	// We assume the HLS directory is "./hls". You could make this configurable.
	cmd, err := transcoder.Start(streamID, h.rtmpAddr, "./hls")
	if err != nil {
		log.Printf("Ingest Error: Failed to start transcoder for %s: %v\n", streamID, err)
		// Important: If transcoding fails, we should probably reject the stream.
		// For simplicity in this tutorial, we'll just log the error.
		return
	}

	// 2. Safely add the stream and its process to our state manager
	h.manager.AddStream(streamID, cmd)

	// 3. Fire the "stream_started" webhook to Node.js in a background Goroutine
	// so we don't block the RTMP server loop.
	go func() {
		err := h.webhookClient.Send("stream_started", streamID)
		if err != nil {
			log.Printf("Webhook Error: Failed to send start event for %s: %v\n", streamID, err)
		} else {
			log.Printf("Webhook: Sent 'stream_started' for %s\n", streamID)
		}
	}()
}

// OnPubStop triggers when a broadcaster disconnects.
func (h *StreamHandler) OnPubStop(info base.PubStopInfo) {
	streamID := info.StreamName
	log.Printf("Ingest: Stream '%s' went OFFLINE\n", streamID)

	// 1. Remove the stream from state and get the running FFmpeg process
	cmd := h.manager.RemoveStream(streamID)

	// 2. If a process was found, kill it.
	if cmd != nil && cmd.Process != nil {
		log.Printf("Ingest: Stopping transcoder for %s (PID %d)\n", streamID, cmd.Process.Pid)
		// Send SIGKILL to immediately stop the process
		if err := cmd.Process.Kill(); err != nil {
			log.Printf("Ingest Error: Failed to kill process for %s: %v\n", streamID, err)
		}
		// Wait for the process to finish up its resources to prevent "zombie processes"
		go cmd.Wait() 
	}

	// 3. Fire the "stream_stopped" webhook to Node.js
	go func() {
		err := h.webhookClient.Send("stream_stopped", streamID)
		if err != nil {
			log.Printf("Webhook Error: Failed to send stop event for %s: %v\n", streamID, err)
		} else {
			log.Printf("Webhook: Sent 'stream_stopped' for %s\n", streamID)
		}
	}()
}

// ----------------------------------------------------------------------
// Empty implementations to satisfy INotifyHandler interface
// ----------------------------------------------------------------------
func (h *StreamHandler) OnServerStart(info base.LalInfo)           {}
func (h *StreamHandler) OnUpdate(info base.UpdateInfo)             {}
func (h *StreamHandler) OnSubStart(info base.SubStartInfo)         {}
func (h *StreamHandler) OnSubStop(info base.SubStopInfo)           {}
func (h *StreamHandler) OnRelayPullStart(info base.PullStartInfo)  {}
func (h *StreamHandler) OnRelayPullStop(info base.PullStopInfo)    {}
func (h *StreamHandler) OnRtmpConnect(info base.RtmpConnectInfo)   {}
func (h *StreamHandler) OnHlsMakeTs(info base.HlsMakeTsInfo)       {}

// StartRTMPServer initializes and runs the lal server.
// UPDATED SIGNATURE: Now accepts the webhook client.
func StartRTMPServer(addr string, manager *state.Manager, wc *webhook.Client) error {
	configJSON := []byte(`{
		"rtmp": {
			"enable": true,
			"addr": "` + addr + `"
		}
	}`)

	// Initialize our custom handler with all necessary dependencies
	handler := &StreamHandler{
		manager:       manager,
		webhookClient: wc,
		rtmpAddr:      addr, // Store the address to pass to the transcoder
	}

	s := logic.NewLalServer(func(option *logic.Option) {
		option.ConfRawContent = configJSON
		option.NotifyHandler = handler
	})

	log.Printf("Ingest: Server configured and listening on %s\n", addr)
	return s.RunLoop()
}