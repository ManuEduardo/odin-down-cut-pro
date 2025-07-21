package downloader

import (
	"log"
	"os/exec"
)

func DownloadVideo(url string) {
	cmd := exec.Command("yt-dlp", "-f", "best", url)
	err := cmd.Run()
	if err != nil {
		log.Printf("Error al descargar video: %v\n", err)
	}
}
