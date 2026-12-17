//go:build windows

package main

import (
	"os/exec"
	"strings"
)

func runPowerShell(script string) (string, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-STA", "-WindowStyle", "Hidden", "-Command", script)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func pickFolderDialog() (string, error) {
	const ps = `[Console]::OutputEncoding=[System.Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description = 'Escolha a pasta de saida dos cortes'; $d.ShowNewFolderButton = $true; if ($d.ShowDialog() -eq 'OK') { Write-Output $d.SelectedPath }`
	return runPowerShell(ps)
}

func pickVideoDialog() (string, error) {
	const ps = `[Console]::OutputEncoding=[System.Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.OpenFileDialog; $d.Title = 'Escolha um video do PC'; $d.Filter = 'Videos|*.mp4;*.mkv;*.webm;*.mov;*.avi;*.m4v|Todos os arquivos|*.*'; if ($d.ShowDialog() -eq 'OK') { Write-Output $d.FileName }`
	return runPowerShell(ps)
}
