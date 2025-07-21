// downloader/processfile.go
package downloader

import (
	"bufio"
	"os"
	"strings"
	"youtube-downloader-go/internal/utils"
)

func ProcessFile(path, modo string) {
	utils.LogInfo("Procesando archivo: " + path + " en modo: " + modo)

	file, err := os.Open(path)
	if err != nil {
		utils.LogInfo("No se pudo abrir archivo: " + err.Error())
		return
	}
	defer file.Close()
	defer os.Remove(path) // Limpiar archivo temporal

	scanner := bufio.NewScanner(file)
	lineCount := 0

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), ",")[0]
		url := strings.TrimSpace(line)

		if strings.HasPrefix(url, "http") {
			lineCount++
			utils.LogInfo("Procesando URL #" + string(rune(lineCount)) + ": " + url)

			if modo == "audio" {
				go DownloadAudio(url)
			} else {
				go DownloadVideo(url)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		utils.LogInfo("Error leyendo archivo: " + err.Error())
		return
	}

	utils.LogInfo("Archivo procesado completamente. URLs encontradas: " + string(rune(lineCount)))
}
