//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"strings"
)

func zenityPick(args ...string) (string, error) {
	if _, err := exec.LookPath("zenity"); err != nil {
		return "", errors.New("seletor de arquivos indisponível; digite o caminho manualmente")
	}
	out, err := exec.Command("zenity", args...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", nil // cancelado pelo usuário
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func pickFolderDialog() (string, error) {
	return zenityPick("--file-selection", "--directory", "--title=Escolha a pasta de saída dos cortes")
}

func pickVideoDialog() (string, error) {
	return zenityPick("--file-selection", "--title=Escolha um vídeo do PC",
		"--file-filter=Vídeos | *.mp4 *.mkv *.webm *.mov *.avi *.m4v",
		"--file-filter=Todos | *")
}
