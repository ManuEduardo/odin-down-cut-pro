package downloader

import (
	"log"
	"os/exec"
)

func DownloadAudio(url string) {
	cmd := exec.Command("yt-dlp", "-x", "--audio-format", "mp3", url)
	err := cmd.Run()
	if err != nil {
		log.Printf("Error al descargar audio: %v\n", err)
	}
}
