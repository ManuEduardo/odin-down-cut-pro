package downloader

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"youtube-downloader-go/internal/utils"
)

func DownloadPlaylist(url, modo string) {
	// Crear tracker de progreso
	tracker := NewProgressTracker(url)
	defer tracker.Remove()

	// Obtener información de la playlist para crear directorio
	playlistInfo, err := getPlaylistInfo(url)
	if err != nil {
		utils.LogInfo("Error obteniendo info de playlist: " + err.Error())
		tracker.SetError("Error obteniendo información")
		return
	}

	// Crear directorio para la playlist
	playlistDir := filepath.Join("playlists", sanitizeFilename(playlistInfo.Title))
	if err := os.MkdirAll(playlistDir, 0755); err != nil {
		utils.LogInfo("Error creando directorio playlist: " + err.Error())
		tracker.SetError("Error creando directorio")
		return
	}

	tracker.SetTitle(playlistInfo.Title)

	// Configurar comando según el modo
	ytdlpCmd := getYtDlpCommand()
	outputTemplate := filepath.Join(playlistDir, "%(playlist_index)s - %(title)s.%(ext)s")

	var cmd *exec.Cmd
	if modo == "audio" {
		cmd = exec.Command(ytdlpCmd,
			"-x",
			"--audio-format", "mp3",
			"--output", outputTemplate,
			"--progress",
			url)
		utils.LogInfo("Iniciando descarga de playlist como audio: " + url)
	} else {
		cmd = exec.Command(ytdlpCmd,
			"-f", "best",
			"--output", outputTemplate,
			"--progress",
			url)
		utils.LogInfo("Iniciando descarga de playlist como video: " + url)
	}

	// Ejecutar con seguimiento de progreso
	if err := executeWithProgress(cmd, tracker); err != nil {
		utils.LogInfo("Error al descargar playlist: " + err.Error())
		tracker.SetError(err.Error())
	} else {
		utils.LogInfo("Playlist descargada exitosamente en: " + playlistDir)
		tracker.SetCompleted()
	}
}

// PlaylistInfo contiene información básica de una playlist
type PlaylistInfo struct {
	Title string
	Count int
}

// getPlaylistInfo obtiene información básica de una playlist
func getPlaylistInfo(url string) (*PlaylistInfo, error) {
	ytdlpCmd := getYtDlpCommand()

	// Obtener título de la playlist
	cmd := exec.Command(ytdlpCmd, "--print", "playlist_title", "--playlist-end", "1", url)
	titleOutput, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("error obteniendo título de playlist: %v", err)
	}

	title := string(titleOutput)
	if title == "" {
		title = "Playlist_Sin_Titulo"
	}

	return &PlaylistInfo{
		Title: sanitizeFilename(title),
		Count: 0, // Se podría obtener el conteo si es necesario
	}, nil
}

// sanitizeFilename limpia un nombre de archivo de caracteres inválidos
func sanitizeFilename(filename string) string {
	// Caracteres inválidos en nombres de archivo
	invalid := `<>:"/\|?*`
	result := ""

	for _, char := range filename {
		if !containsRune(invalid, char) && char != '\n' && char != '\r' {
			result += string(char)
		} else {
			result += "_"
		}
	}

	// Limitar longitud
	if len(result) > 100 {
		result = result[:100]
	}

	return result
}

// containsRune verifica si una cadena contiene un rune específico
func containsRune(s string, r rune) bool {
	for _, char := range s {
		if char == r {
			return true
		}
	}
	return false
}
