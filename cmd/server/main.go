package main

import (
	"audio-streamer/internal/audio"
	"audio-streamer/internal/streaming"
	"audio-streamer/internal/web"
	"log"
	"net/http"
)

func main() {
	log.Println("Starting Audio Streamer Server...")

	audioCapture := audio.NewCapture()
	defer audioCapture.Close()

	hub := streaming.NewHub()
	go hub.Run()

	go func() {
		if err := audioCapture.Start(hub.Broadcast); err != nil {
			log.Fatal("Failed to start audio capture:", err)
		}
	}()

	webHandler := web.NewHandler(hub)
	
	http.HandleFunc("/", webHandler.ServeHome)
	http.HandleFunc("/ws", webHandler.ServeWS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/"))))

	log.Println("Server starting on :80 (accessible from all network interfaces)")
	log.Fatal(http.ListenAndServe(":80", nil))
}