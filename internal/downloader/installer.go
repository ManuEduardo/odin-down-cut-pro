package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"youtube-downloader-go/internal/utils"
)

// CheckAndInstallYtDlp verifica si yt-dlp está instalado y lo instala si no lo está
func CheckAndInstallYtDlp() error {
	// Verificar si yt-dlp ya está disponible
	if isYtDlpAvailable() {
		utils.LogInfo("yt-dlp ya está instalado y disponible")
		return nil
	}

	utils.LogInfo("yt-dlp no encontrado. Procediendo con la instalación...")

	// Crear directorio para binarios si no existe
	binDir := filepath.Join(".", "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return fmt.Errorf("error creando directorio bin: %v", err)
	}

	// Determinar la URL de descarga según el sistema operativo
	downloadURL := getYtDlpURL()
	filename := getYtDlpFilename()
	filePath := filepath.Join(binDir, filename)

	utils.LogInfo(fmt.Sprintf("Descargando yt-dlp desde: %s", downloadURL))

	// Descargar yt-dlp
	if err := downloadFile(filePath, downloadURL); err != nil {
		return fmt.Errorf("error descargando yt-dlp: %v", err)
	}

	// Hacer ejecutable en sistemas Unix
	if runtime.GOOS != "windows" {
		if err := os.Chmod(filePath, 0755); err != nil {
			return fmt.Errorf("error haciendo ejecutable yt-dlp: %v", err)
		}
	}

	utils.LogInfo("yt-dlp instalado correctamente en " + filePath)
	return nil
}

// isYtDlpAvailable verifica si yt-dlp está disponible en el sistema
func isYtDlpAvailable() bool {
	// Primero revisar en PATH
	if _, err := exec.LookPath("yt-dlp"); err == nil {
		return true
	}

	// Revisar en directorio local bin
	localPath := getLocalYtDlpPath()
	if _, err := os.Stat(localPath); err == nil {
		return true
	}

	return false
}

// getYtDlpCommand retorna el comando correcto para ejecutar yt-dlp
func getYtDlpCommand() string {
	// Intentar usar yt-dlp del PATH primero
	if _, err := exec.LookPath("yt-dlp"); err == nil {
		return "yt-dlp"
	}

	// Usar la versión local
	return getLocalYtDlpPath()
}

// getLocalYtDlpPath retorna la ruta local de yt-dlp
func getLocalYtDlpPath() string {
	filename := getYtDlpFilename()
	return filepath.Join(".", "bin", filename)
}

// getYtDlpURL retorna la URL de descarga según el sistema operativo
func getYtDlpURL() string {
	baseURL := "https://github.com/yt-dlp/yt-dlp/releases/download/2025.06.30/"

	switch runtime.GOOS {
	case "windows":
		return baseURL + "yt-dlp.exe"
	case "darwin":
		return baseURL + "yt-dlp_macos"
	default: // linux y otros
		return baseURL + "yt-dlp"
	}
}

// getYtDlpFilename retorna el nombre del archivo según el sistema operativo
func getYtDlpFilename() string {
	switch runtime.GOOS {
	case "windows":
		return "yt-dlp.exe"
	case "darwin":
		return "yt-dlp_macos"
	default:
		return "yt-dlp"
	}
}

// downloadFile descarga un archivo desde una URL
func downloadFile(filepath, url string) error {
	// Crear el archivo
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	// Realizar la petición HTTP
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Verificar que la respuesta sea exitosa
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("error descargando: código de estado %d", resp.StatusCode)
	}

	// Crear un reader con barra de progreso
	progressReader := &ProgressReader{
		Reader: resp.Body,
		Total:  resp.ContentLength,
	}

	// Copiar el contenido
	_, err = io.Copy(out, progressReader)
	fmt.Println() // Nueva línea después de la barra de progreso

	return err
}

// ProgressReader implementa io.Reader con barra de progreso
type ProgressReader struct {
	io.Reader
	Total int64
	Readd int64
}

func (pr *ProgressReader) Read(p []byte) (int, error) {
	n, err := pr.Reader.Read(p)
	pr.Readd += int64(n)

	if pr.Total > 0 {
		percentage := float64(pr.Readd) / float64(pr.Total) * 100
		fmt.Printf("\rDescargando yt-dlp: %.1f%% [%s]",
			percentage,
			strings.Repeat("=", int(percentage/2))+strings.Repeat(" ", 50-int(percentage/2)))
	}

	return n, err
}
