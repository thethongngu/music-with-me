package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type SongStatus string

const (
	StatusDownloading SongStatus = "downloading"
	StatusReady       SongStatus = "ready"
	StatusPlaying     SongStatus = "playing"
	StatusDone        SongStatus = "done"
)

type Song struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	URL       string     `json:"url"`
	FilePath  string     `json:"-"`
	Duration  float64    `json:"duration"`
	Status    SongStatus `json:"status"`
}

type PlayerState struct {
	mu                sync.RWMutex
	queue             []*Song
	currentIndex      int
	playbackStartTime time.Time
	playing           bool
	sseClients        map[chan struct{}]struct{}
}

var state = &PlayerState{
	currentIndex: -1,
	sseClients:   make(map[chan struct{}]struct{}),
}

func main() {
	os.MkdirAll("downloads", 0755)
	go cleanupDownloads()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/queue", handleQueue)
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/events", handleSSE)
	mux.HandleFunc("/audio/", handleAudio)
	// Serve SvelteKit build output; fall back to index.html for SPA routing
	mux.Handle("/", spaFileServer("webui/build"))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleQueue(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		state.mu.RLock()
		queue := state.queue
		if queue == nil {
			queue = []*Song{}
		}
		state.mu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(queue)

	case http.MethodPost:
		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
			http.Error(w, `{"error":"url required"}`, http.StatusBadRequest)
			return
		}

		song := &Song{
			URL:    req.URL,
			Status: StatusDownloading,
		}

		// Extract video ID from URL for use as our song ID
		songID := fmt.Sprintf("song_%d", time.Now().UnixNano())
		song.ID = songID

		state.mu.Lock()
		state.queue = append(state.queue, song)
		state.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(song)
		broadcast()

		// Download in background
		go downloadSong(song)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func downloadSong(song *Song) {
	outTemplate := filepath.Join("downloads", song.ID+".%(ext)s")
	finalPath := filepath.Join("downloads", song.ID+".mp3")

	// First, get metadata (title + duration) without downloading
	metaCmd := exec.Command("yt-dlp",
		"--no-download",
		"--print", "title",
		"--print", "duration",
		"--no-playlist",
		song.URL,
	)
	var metaStderr strings.Builder
	metaCmd.Stderr = &metaStderr
	metaOut, err := metaCmd.Output()
	if err != nil {
		log.Printf("yt-dlp metadata error for %s: %v\nstderr: %s", song.URL, err, metaStderr.String())
		state.mu.Lock()
		song.Status = "error"
		state.mu.Unlock()
		broadcast()
		return
	}

	lines := strings.Split(strings.TrimSpace(string(metaOut)), "\n")
	title := "Unknown"
	duration := 0.0
	if len(lines) >= 1 {
		title = strings.TrimSpace(lines[0])
	}
	if len(lines) >= 2 {
		duration, _ = strconv.ParseFloat(strings.TrimSpace(lines[1]), 64)
	}

	// Update title early so UI shows it while downloading
	state.mu.Lock()
	song.Title = title
	state.mu.Unlock()
	broadcast()

	// Now download the audio
	dlCmd := exec.Command("yt-dlp",
		"-x",
		"--audio-format", "mp3",
		"--audio-quality", "128K",
		"-o", outTemplate,
		"--no-playlist",
		song.URL,
	)
	var dlStderr strings.Builder
	dlCmd.Stderr = &dlStderr
	dlOut, err := dlCmd.Output()
	if err != nil {
		log.Printf("yt-dlp download error for %s: %v\nstdout: %s\nstderr: %s",
			song.URL, err, string(dlOut), dlStderr.String())
		state.mu.Lock()
		song.Status = "error"
		state.mu.Unlock()
		broadcast()
		return
	}
	log.Printf("yt-dlp download complete for %s: %s", song.ID, title)

	// Verify file exists
	if _, err := os.Stat(finalPath); err != nil {
		log.Printf("downloaded file not found at %s: %v", finalPath, err)
		state.mu.Lock()
		song.Status = "error"
		state.mu.Unlock()
		broadcast()
		return
	}

	// If duration parsing failed, try ffprobe
	if duration <= 0 {
		duration = probeDuration(finalPath)
	}

	state.mu.Lock()
	song.Title = title
	song.FilePath = finalPath
	song.Duration = duration
	song.Status = StatusReady
	state.mu.Unlock()

	log.Printf("Song ready: %s (%.0fs)", title, duration)
	broadcast()
	tryStartPlayback()
}

func probeDuration(path string) float64 {
	cmd := exec.Command("ffprobe", "-v", "quiet", "-print_format", "json", "-show_format", path)
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	var result struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if json.Unmarshal(out, &result) == nil {
		d, _ := strconv.ParseFloat(result.Format.Duration, 64)
		return d
	}
	return 0
}

func tryStartPlayback() {
	state.mu.Lock()
	defer state.mu.Unlock()

	if state.playing {
		return
	}

	// Find next ready song
	for i := state.currentIndex + 1; i < len(state.queue); i++ {
		if state.queue[i].Status == StatusReady {
			state.currentIndex = i
			state.queue[i].Status = StatusPlaying
			state.playbackStartTime = time.Now()
			state.playing = true

			duration := state.queue[i].Duration
			go func() {
				time.Sleep(time.Duration(duration*1000) * time.Millisecond)
				advanceSong()
			}()

			go broadcast()
			return
		}
	}
}

func advanceSong() {
	state.mu.Lock()
	if !state.playing || state.currentIndex < 0 || state.currentIndex >= len(state.queue) {
		state.mu.Unlock()
		return
	}

	state.queue[state.currentIndex].Status = StatusDone
	state.playing = false
	state.mu.Unlock()

	broadcast()
	tryStartPlayback()
}

type FullState struct {
	CurrentSong  *Song   `json:"currentSong"`
	CurrentIndex int     `json:"currentIndex"`
	Elapsed      float64 `json:"elapsed"`
	ServerTime   int64   `json:"serverTime"`
	Playing      bool    `json:"playing"`
	Listeners    int     `json:"listeners"`
	Queue        []*Song `json:"queue"`
}

// buildState creates a snapshot of the current state. Caller must hold state.mu (RLock or Lock).
func buildState() FullState {
	fs := FullState{
		CurrentIndex: state.currentIndex,
		ServerTime:   time.Now().UnixMilli(),
		Playing:      state.playing,
		Listeners:    len(state.sseClients),
		Queue:        state.queue,
	}
	if fs.Queue == nil {
		fs.Queue = []*Song{}
	}
	if state.playing && state.currentIndex >= 0 && state.currentIndex < len(state.queue) {
		fs.CurrentSong = state.queue[state.currentIndex]
		fs.Elapsed = time.Since(state.playbackStartTime).Seconds()
	}
	return fs
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	state.mu.RLock()
	fs := buildState()
	state.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fs)
}

func handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan struct{}, 1)
	state.mu.Lock()
	state.sseClients[ch] = struct{}{}
	state.mu.Unlock()
	broadcast()

	defer func() {
		state.mu.Lock()
		delete(state.sseClients, ch)
		state.mu.Unlock()
		broadcast()
	}()

	sendState := func() {
		state.mu.RLock()
		fs := buildState()
		state.mu.RUnlock()
		data, _ := json.Marshal(fs)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	// Send initial state
	sendState()

	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-ch:
			sendState()
		case <-heartbeat.C:
			fmt.Fprintf(w, ": heartbeat\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func broadcast() {
	state.mu.RLock()
	defer state.mu.RUnlock()

	for ch := range state.sseClients {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func handleAudio(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/audio/")
	if id == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	state.mu.RLock()
	var song *Song
	for _, s := range state.queue {
		if s.ID == id {
			song = s
			break
		}
	}
	state.mu.RUnlock()

	if song == nil || song.FilePath == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	http.ServeFile(w, r, song.FilePath)
}

// cleanupDownloads runs every hour, keeping only the 10 most recent files in downloads/.
func cleanupDownloads() {
	const maxFiles = 10
	for {
		entries, err := os.ReadDir("downloads")
		if err != nil {
			log.Printf("cleanup: failed to read downloads dir: %v", err)
			time.Sleep(time.Hour)
			continue
		}

		type fileEntry struct {
			name    string
			modTime time.Time
		}

		var files []fileEntry
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			files = append(files, fileEntry{name: e.Name(), modTime: info.ModTime()})
		}

		if len(files) > maxFiles {
			// Sort newest first
			sort.Slice(files, func(i, j int) bool {
				return files[i].modTime.After(files[j].modTime)
			})
			for _, f := range files[maxFiles:] {
				path := filepath.Join("downloads", f.name)
				if err := os.Remove(path); err != nil {
					log.Printf("cleanup: failed to remove %s: %v", path, err)
				} else {
					log.Printf("cleanup: removed old file %s", f.name)
				}
			}
		}

		time.Sleep(time.Hour)
	}
}

// spaFileServer serves static files from dir, falling back to index.html for SPA routing.
func spaFileServer(dir string) http.Handler {
	fs := http.Dir(dir)
	fileServer := http.FileServer(fs)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Try to open the requested file
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}
		if _, err := fs.Open(path); err != nil {
			// File not found — serve index.html for SPA client-side routing
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}
