package transcoder

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"log"
)

// Start launches an FFmpeg process in the background.
// It returns the running command object so it can be killed later.
func Start(streamID string, rtmpAddr string, baseHlsDir string) (*exec.Cmd, error) {
	// 1. Construct paths. We'll create a sub-folder for each stream.
	// e.g. ./hls/user_123/
	streamDir := filepath.Join(baseHlsDir, streamID)
	playlistPath := filepath.Join(streamDir, "index.m3u8")

	// Ensure the directory exists
	if err := os.MkdirAll(streamDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create stream directory %s: %w", streamDir, err)
	}

	// 2. Construct the input URL.
	// Note: We assume the app name is always "live".
	inputURL := fmt.Sprintf("rtmp://%s/live/%s", rtmpAddr, streamID)

	log.Printf("Transcoder: Starting FFmpeg for stream %s input: %s", streamID, inputURL)

	cmd := exec.Command(
		"ffmpeg",
		"-y",            // Overwrite output files without asking
		"-i", inputURL,  // Input RTMP stream
		"-c:v", "copy",  // Copy video stream (no re-encoding, low CPU)
		"-c:a", "copy",  // Copy audio stream (no re-encoding, low CPU)
		"-f", "hls",     // Output format
		"-hls_time", "2",        // 2-second segment duration
		"-hls_list_size", "5",   // Keep only the last 5 segments in the playlist
		"-hls_flags", "delete_segments", // Automatically delete old .ts files
		playlistPath,            // Output file path
	)

	// 3. Redirect FFmpeg's error log to our server's terminal for debugging.
	// In production, you might pipe this to a log file instead.
	cmd.Stderr = os.Stderr

	// 4. Start the process asynchronously in the background.
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start ffmpeg: %w", err)
	}

	return cmd, nil
}