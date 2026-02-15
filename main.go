package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

type SongStatus string

const (
	StatusReady   SongStatus = "ready"
	StatusPlaying SongStatus = "playing"
	StatusDone    SongStatus = "done"
)

type Song struct {
	ID       string     `json:"id"`
	Title    string     `json:"title"`
	URL      string     `json:"url"`
	VideoID  string     `json:"videoId"`
	Duration float64    `json:"duration"`
	Status   SongStatus `json:"status"`
}

type PlayerState struct {
	mu                sync.RWMutex
	queue             []*Song
	currentIndex      int
	playbackStartTime time.Time
	playing           bool
	sseClients        map[chan struct{}]struct{}
	advanceTimer      *time.Timer
}

var state = &PlayerState{
	currentIndex: -1,
	sseClients:   make(map[chan struct{}]struct{}),
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/queue", handleQueue)
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/events", handleSSE)
	mux.HandleFunc("/api/duration", handleDuration)
	// Serve SvelteKit build output; fall back to index.html for SPA routing
	mux.Handle("/", spaFileServer("webui/build"))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// extractVideoID parses a YouTube URL and returns the video ID.
func extractVideoID(rawURL string) (string, error) {
	// Handle youtu.be short links
	if strings.Contains(rawURL, "youtu.be/") {
		u, err := url.Parse(rawURL)
		if err != nil {
			return "", fmt.Errorf("invalid URL")
		}
		id := strings.TrimPrefix(u.Path, "/")
		if id == "" {
			return "", fmt.Errorf("no video ID found")
		}
		return id, nil
	}

	// Handle youtube.com URLs
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL")
	}

	// /watch?v=ID
	if v := u.Query().Get("v"); v != "" {
		return v, nil
	}

	// /shorts/ID, /embed/ID, /v/ID
	re := regexp.MustCompile(`^/(shorts|embed|v)/([a-zA-Z0-9_-]+)`)
	if m := re.FindStringSubmatch(u.Path); m != nil {
		return m[2], nil
	}

	return "", fmt.Errorf("could not extract video ID from URL")
}

// fetchTitle fetches the video title via YouTube's oEmbed API.
func fetchTitle(videoID string) string {
	oembedURL := "https://www.youtube.com/oembed?url=" + url.QueryEscape("https://www.youtube.com/watch?v="+videoID) + "&format=json"
	resp, err := http.Get(oembedURL)
	if err != nil {
		log.Printf("oEmbed fetch error: %v", err)
		return "Unknown"
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "Unknown"
	}

	var result struct {
		Title string `json:"title"`
	}
	if json.Unmarshal(body, &result) == nil && result.Title != "" {
		return result.Title
	}
	return "Unknown"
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

		videoID, err := extractVideoID(req.URL)
		if err != nil {
			http.Error(w, `{"error":"invalid YouTube URL"}`, http.StatusBadRequest)
			return
		}

		title := fetchTitle(videoID)

		song := &Song{
			ID:      fmt.Sprintf("song_%d", time.Now().UnixNano()),
			URL:     req.URL,
			VideoID: videoID,
			Title:   title,
			Status:  StatusReady,
		}

		state.mu.Lock()
		state.queue = append(state.queue, song)
		state.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(song)
		broadcast()

		tryStartPlayback()

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleDuration(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID       string  `json:"id"`
		Duration float64 `json:"duration"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.Duration <= 0 {
		http.Error(w, `{"error":"id and positive duration required"}`, http.StatusBadRequest)
		return
	}

	state.mu.Lock()
	var found *Song
	for _, s := range state.queue {
		if s.ID == req.ID {
			s.Duration = req.Duration
			found = s
			break
		}
	}

	// If this is the currently playing song, restart the advance timer
	if found != nil && state.playing && state.currentIndex >= 0 &&
		state.currentIndex < len(state.queue) && state.queue[state.currentIndex].ID == req.ID {
		remaining := req.Duration - time.Since(state.playbackStartTime).Seconds()
		if remaining < 0 {
			remaining = 0
		}
		if state.advanceTimer != nil {
			state.advanceTimer.Stop()
		}
		state.advanceTimer = time.AfterFunc(time.Duration(remaining*1000)*time.Millisecond, advanceSong)
	}
	state.mu.Unlock()

	if found == nil {
		http.Error(w, `{"error":"song not found"}`, http.StatusNotFound)
		return
	}

	broadcast()
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"ok":true}`)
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
			if duration > 0 {
				if state.advanceTimer != nil {
					state.advanceTimer.Stop()
				}
				state.advanceTimer = time.AfterFunc(time.Duration(duration*1000)*time.Millisecond, advanceSong)
			}
			// If duration is 0 (unknown), timer will be set when client reports duration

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
	state.advanceTimer = nil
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
