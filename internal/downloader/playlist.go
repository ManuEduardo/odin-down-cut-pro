package downloader

func DownloadPlaylist(url, modo string) {
	if modo == "audio" {
		DownloadAudio(url)
	} else {
		DownloadVideo(url)
	}
}
