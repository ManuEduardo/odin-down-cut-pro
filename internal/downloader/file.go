package downloader

import (
	"bufio"
	"log"
	"os"
	"strings"
)

func ProcessFile(path, modo string) {
	file, err := os.Open(path)
	if err != nil {
		log.Printf("No se pudo abrir archivo: %v", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), ",")[0]
		url := strings.TrimSpace(line)

		if strings.HasPrefix(url, "http") {
			if modo == "audio" {
				go DownloadAudio(url)
			} else {
				go DownloadVideo(url)
			}
		}
	}
}
