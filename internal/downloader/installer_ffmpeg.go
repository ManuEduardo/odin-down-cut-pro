package downloader

import (
	"archive/zip"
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

// CheckAndInstallFFmpeg verifica si FFmpeg está instalado y lo instala si no lo está
func CheckAndInstallFFmpeg() error {
	// Verificar si FFmpeg ya está disponible
	if isFFmpegAvailable() {
		utils.LogInfo("FFmpeg ya está instalado y disponible")
		return nil
	}

	utils.LogInfo("FFmpeg no encontrado. Procediendo con la instalación...")

	// Crear directorio para binarios si no existe
	binDir := filepath.Join(".", "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return fmt.Errorf("error creando directorio bin: %v", err)
	}

	// Solo soportamos Windows para descarga automática
	if runtime.GOOS != "windows" {
		return fmt.Errorf("instalación automática de FFmpeg solo soportada en Windows. Por favor instala FFmpeg manualmente")
	}

	// Descargar e instalar FFmpeg para Windows
	if err := downloadAndInstallFFmpegWindows(binDir); err != nil {
		return fmt.Errorf("error instalando FFmpeg: %v", err)
	}

	utils.LogInfo("FFmpeg instalado correctamente")
	return nil
}

// isFFmpegAvailable verifica si FFmpeg está disponible en el sistema
func isFFmpegAvailable() bool {
	// Verificar ffmpeg en PATH
	if _, err := exec.LookPath("ffmpeg"); err == nil {
		// También verificar ffprobe
		if _, err := exec.LookPath("ffprobe"); err == nil {
			return true
		}
	}

	// Verificar en directorio local bin
	localFFmpegPath := getLocalFFmpegPath()
	localFFprobePath := getLocalFFprobePath()

	if _, err := os.Stat(localFFmpegPath); err == nil {
		if _, err := os.Stat(localFFprobePath); err == nil {
			return true
		}
	}

	return false
}

// GetFFmpegCommand retorna el comando correcto para ejecutar ffmpeg (función pública)
func GetFFmpegCommand() string {
	return getFFmpegCommand()
}

// GetFFprobeCommand retorna el comando correcto para ejecutar ffprobe (función pública)
func GetFFprobeCommand() string {
	return getFFprobeCommand()
}

// getFFmpegCommand retorna el comando correcto para ejecutar ffmpeg
func getFFmpegCommand() string {
	// Intentar usar ffmpeg del PATH primero
	if _, err := exec.LookPath("ffmpeg"); err == nil {
		return "ffmpeg"
	}

	// Usar la versión local
	return getLocalFFmpegPath()
}

// getFFprobeCommand retorna el comando correcto para ejecutar ffprobe
func getFFprobeCommand() string {
	// Intentar usar ffprobe del PATH primero
	if _, err := exec.LookPath("ffprobe"); err == nil {
		return "ffprobe"
	}

	// Usar la versión local
	return getLocalFFprobePath()
}

// getLocalFFmpegPath retorna la ruta local de ffmpeg
func getLocalFFmpegPath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(".", "bin", "ffmpeg.exe")
	}
	return filepath.Join(".", "bin", "ffmpeg")
}

// getLocalFFprobePath retorna la ruta local de ffprobe
func getLocalFFprobePath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(".", "bin", "ffprobe.exe")
	}
	return filepath.Join(".", "bin", "ffprobe")
}

// downloadAndInstallFFmpegWindows descarga e instala FFmpeg para Windows
func downloadAndInstallFFmpegWindows(binDir string) error {
	// URL de descarga de FFmpeg para Windows (versión esencial)
	downloadURL := "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip"

	utils.LogInfo(fmt.Sprintf("Descargando FFmpeg desde: %s", downloadURL))

	// Crear archivo temporal para el ZIP
	tempZipPath := filepath.Join(binDir, "ffmpeg-temp.zip")

	// Descargar el archivo ZIP
	if err := downloadFileWithProgress(tempZipPath, downloadURL, "FFmpeg"); err != nil {
		return fmt.Errorf("error descargando FFmpeg: %v", err)
	}

	// Extraer los ejecutables del ZIP
	if err := extractFFmpegFromZip(tempZipPath, binDir); err != nil {
		os.Remove(tempZipPath) // Limpiar archivo temporal
		return fmt.Errorf("error extrayendo FFmpeg: %v", err)
	}

	// Limpiar archivo temporal
	os.Remove(tempZipPath)

	utils.LogInfo("FFmpeg extraído e instalado correctamente")
	return nil
}

// extractFFmpegFromZip extrae ffmpeg.exe y ffprobe.exe del archivo ZIP
func extractFFmpegFromZip(zipPath, destDir string) error {
	// Abrir el archivo ZIP
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	utils.LogInfo("Extrayendo FFmpeg del archivo ZIP...")

	// Buscar y extraer ffmpeg.exe y ffprobe.exe
	var ffmpegFound, ffprobeFound bool

	for _, file := range reader.File {
		// Buscar archivos que terminen en ffmpeg.exe o ffprobe.exe
		if strings.HasSuffix(file.Name, "ffmpeg.exe") {
			if err := extractFileFromZip(file, filepath.Join(destDir, "ffmpeg.exe")); err != nil {
				return fmt.Errorf("error extrayendo ffmpeg.exe: %v", err)
			}
			ffmpegFound = true
			utils.LogInfo("✅ ffmpeg.exe extraído")
		} else if strings.HasSuffix(file.Name, "ffprobe.exe") {
			if err := extractFileFromZip(file, filepath.Join(destDir, "ffprobe.exe")); err != nil {
				return fmt.Errorf("error extrayendo ffprobe.exe: %v", err)
			}
			ffprobeFound = true
			utils.LogInfo("✅ ffprobe.exe extraído")
		}

		// Si encontramos ambos, podemos parar
		if ffmpegFound && ffprobeFound {
			break
		}
	}

	if !ffmpegFound {
		return fmt.Errorf("ffmpeg.exe no encontrado en el archivo ZIP")
	}
	if !ffprobeFound {
		return fmt.Errorf("ffprobe.exe no encontrado en el archivo ZIP")
	}

	return nil
}

// extractFileFromZip extrae un archivo específico del ZIP
func extractFileFromZip(file *zip.File, destPath string) error {
	// Abrir el archivo dentro del ZIP
	rc, err := file.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	// Crear el archivo de destino
	outFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	// Copiar el contenido
	_, err = io.Copy(outFile, rc)
	return err
}

// downloadFileWithProgress descarga un archivo con barra de progreso personalizada
func downloadFileWithProgress(filepath, url, name string) error {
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
	progressReader := &FFmpegProgressReader{
		Reader: resp.Body,
		Total:  resp.ContentLength,
		Name:   name,
	}

	// Copiar el contenido
	_, err = io.Copy(out, progressReader)
	fmt.Println() // Nueva línea después de la barra de progreso

	return err
}

// FFmpegProgressReader implementa io.Reader con barra de progreso para FFmpeg
type FFmpegProgressReader struct {
	io.Reader
	Total int64
	Readd int64
	Name  string
}

func (pr *FFmpegProgressReader) Read(p []byte) (int, error) {
	n, err := pr.Reader.Read(p)
	pr.Readd += int64(n)

	if pr.Total > 0 {
		percentage := float64(pr.Readd) / float64(pr.Total) * 100
		mb := float64(pr.Readd) / (1024 * 1024)
		totalMB := float64(pr.Total) / (1024 * 1024)

		fmt.Printf("\rDescargando %s: %.1f%% [%.1f/%.1f MB] [%s]",
			pr.Name,
			percentage,
			mb,
			totalMB,
			strings.Repeat("=", int(percentage/2))+strings.Repeat(" ", 50-int(percentage/2)))
	}

	return n, err
}

// TestFFmpegInstallation prueba que FFmpeg esté funcionando correctamente
func TestFFmpegInstallation() error {
	// Probar ffmpeg
	ffmpegCmd := getFFmpegCommand()
	cmd := exec.Command(ffmpegCmd, "-version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error ejecutando ffmpeg: %v", err)
	}

	// Probar ffprobe
	ffprobeCmd := getFFprobeCommand()
	cmd = exec.Command(ffprobeCmd, "-version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error ejecutando ffprobe: %v", err)
	}

	return nil
}
