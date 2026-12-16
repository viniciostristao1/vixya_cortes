package main

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web/index.html
var webIndex []byte

const appVersion = "1.0.2"

type State struct {
	Busy       bool    `json:"busy"`
	Phase      string  `json:"phase"`
	Progress   float64 `json:"progress"`
	Status     string  `json:"status"`
	Error      string  `json:"error"`
	HasInput   bool    `json:"has_input"`
	InputName  string  `json:"input_name"`
	URL        string  `json:"url"`
	Duration   float64 `json:"duration"`
	HasOutput  bool    `json:"has_output"`
	OutputName string  `json:"output_name"`
	OutputPath string  `json:"output_path"`
	ToolsOK    bool    `json:"tools_ok"`
	ToolsError string  `json:"tools_error"`
	Last       string  `json:"last"`
	Version    string  `json:"version"`
}

type app struct {
	mu           sync.Mutex
	state        State
	baseDir      string
	downloadsDir string
	cutsDir      string
	exeDir       string
	ytdlpPath    string
	ffmpegPath   string
	ffprobePath  string
	currentInput string
	lastOutput   string
	manifestPath string
}

func main() {
	noBrowser := flag.Bool("no-browser", false, "não abrir o navegador automaticamente")
	portFlag := flag.Int("port", 0, "porta local (0 = automática)")
	flag.Parse()

	exeDir := executableDir()
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	baseDir := filepath.Join(home, "Videos", "VixyaCortes")
	downloadsDir := filepath.Join(baseDir, "downloads")
	cutsDir := filepath.Join(baseDir, "cortes")
	_ = os.MkdirAll(downloadsDir, 0o755)
	_ = os.MkdirAll(cutsDir, 0o755)

	a := &app{
		baseDir:      baseDir,
		downloadsDir: downloadsDir,
		cutsDir:      cutsDir,
		exeDir:       exeDir,
		manifestPath: filepath.Join(baseDir, "ultimo_download.txt"),
	}
	a.ytdlpPath = findTool(exeDir, "yt-dlp")
	a.ffmpegPath = findTool(exeDir, "ffmpeg")
	a.ffprobePath = findTool(exeDir, "ffprobe")
	a.state = State{Phase: "idle", Status: "Cole o link do YouTube para começar."}
	a.checkTools()

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *portFlag))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao abrir a porta local: %v\n", err)
		os.Exit(1)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	uiURL := fmt.Sprintf("http://127.0.0.1:%d/", port)

	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/api/state", a.handleState)
	mux.HandleFunc("/api/download", a.handleDownload)
	mux.HandleFunc("/api/cut", a.handleCut)
	mux.HandleFunc("/api/video", a.handleVideo)
	mux.HandleFunc("/api/output", a.handleOutput)

	srv := &http.Server{Handler: mux}
	fmt.Printf("Vixya Cortes %s\n", appVersion)
	fmt.Printf("Aberto em: %s\n", uiURL)
	fmt.Printf("Pasta de trabalho: %s\n", baseDir)
	fmt.Println("Feche esta janela para encerrar.")
	if !*noBrowser {
		openBrowser(uiURL)
	}
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(os.Stderr, "Erro no servidor local: %v\n", err)
		os.Exit(1)
	}
}

func executableDir() string {
	exe, err := os.Executable()
	if err == nil {
		if real, err2 := filepath.EvalSymlinks(exe); err2 == nil {
			exe = real
		}
		return filepath.Dir(exe)
	}
	wd, _ := os.Getwd()
	return wd
}

func findTool(exeDir, name string) string {
	var candidates []string
	if runtime.GOOS == "windows" {
		candidates = append(candidates, filepath.Join(exeDir, name+".exe"))
	}
	candidates = append(candidates, filepath.Join(exeDir, name))
	if p, err := exec.LookPath(name); err == nil {
		candidates = append(candidates, p)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func (a *app) checkTools() {
	a.mu.Lock()
	defer a.mu.Unlock()
	var missing []string
	if a.ytdlpPath == "" {
		missing = append(missing, "yt-dlp.exe")
	}
	if a.ffmpegPath == "" {
		missing = append(missing, "ffmpeg.exe")
	}
	if a.ffprobePath == "" {
		missing = append(missing, "ffprobe.exe")
	}
	if len(missing) == 0 {
		a.state.ToolsOK = true
		a.state.ToolsError = ""
	} else {
		a.state.ToolsOK = false
		a.state.ToolsError = "Arquivos ausentes na pasta do programa: " + strings.Join(missing, ", ")
	}
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}

func (a *app) envWithTools() []string {
	sep := ":"
	if runtime.GOOS == "windows" {
		sep = ";"
	}
	return append(os.Environ(), "PATH="+a.exeDir+sep+os.Getenv("PATH"))
}

func (a *app) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(webIndex)
}

func (a *app) snapshot() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.state
	s.Version = appVersion
	s.HasInput = a.currentInput != ""
	if s.HasInput {
		s.InputName = filepath.Base(a.currentInput)
	}
	s.HasOutput = a.lastOutput != ""
	if s.HasOutput {
		s.OutputName = filepath.Base(a.lastOutput)
		s.OutputPath = a.lastOutput
	}
	return s
}

func (a *app) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.snapshot())
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	return origin == "http://"+r.Host
}

func (a *app) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "origem não permitida", http.StatusForbidden)
		return
	}
	var req struct {
		URL     string `json:"url"`
		Confirm bool   `json:"confirm"`
		Browser string `json:"browser"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pedido inválido"})
		return
	}
	if !req.Confirm {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Confirme que você tem direito de usar este vídeo."})
		return
	}
	u := strings.TrimSpace(req.URL)
	if err := validateYouTubeURL(u); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	browser := strings.ToLower(strings.TrimSpace(req.Browser))
	if browser != "" && browser != "chrome" && browser != "edge" && browser != "firefox" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Navegador de cookies inválido."})
		return
	}
	if a.ytdlpPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "yt-dlp.exe não encontrado na pasta do programa."})
		return
	}

	a.mu.Lock()
	if a.state.Busy {
		a.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Já existe uma tarefa em andamento. Espere terminar."})
		return
	}
	a.state.Busy = true
	a.state.Phase = "download"
	a.state.Progress = 0
	a.state.Status = "Baixando vídeo..."
	a.state.Error = ""
	a.state.URL = u
	a.state.Last = "download"
	a.mu.Unlock()

	go a.runDownload(u, browser)
	writeJSON(w, http.StatusAccepted, map[string]string{"ok": "iniciado"})
}

func validateYouTubeURL(raw string) error {
	if raw == "" {
		return errors.New("Cole o link do vídeo.")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("Link inválido.")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("O link precisa começar com https://")
	}
	host := strings.ToLower(u.Hostname())
	host = strings.TrimPrefix(host, "www.")
	allowed := map[string]bool{
		"youtube.com":       true,
		"m.youtube.com":     true,
		"music.youtube.com": true,
		"youtu.be":          true,
	}
	if !allowed[host] {
		return errors.New("Só é aceito link do YouTube (youtube.com ou youtu.be).")
	}
	return nil
}

func (a *app) runDownload(rawURL, browser string) {
	fail := func(msg string) {
		a.mu.Lock()
		a.state.Busy = false
		a.state.Phase = "idle"
		a.state.Error = msg
		a.state.Status = "Não foi possível baixar."
		a.mu.Unlock()
	}

	_ = os.Remove(a.manifestPath)
	args := []string{
		"--no-playlist",
		"--no-warnings",
		"--newline",
		"--progress",
		"--progress-template", "download:%(progress._percent_str)s",
		"--print-to-file", "after_move:filepath", a.manifestPath,
		"--windows-filenames",
		"-f", "bv*[height<=1080][ext=mp4]+ba[ext=m4a]/b[ext=mp4]/best",
		"-o", filepath.Join(a.downloadsDir, "%(title).80s [%(id)s].%(ext)s"),
	}
	if browser != "" {
		args = append(args, "--cookies-from-browser", browser)
	}
	args = append(args, rawURL)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.ytdlpPath, args...)
	cmd.Dir = a.downloadsDir
	cmd.Env = a.envWithTools()
	var stderr bytes.Buffer
	parser := &lineParser{fn: func(line string) {
		if strings.HasPrefix(line, "download:") {
			v := strings.TrimSpace(strings.TrimPrefix(line, "download:"))
			v = strings.TrimSuffix(v, "%")
			if p, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
				p = math.Max(0, math.Min(100, p))
				a.mu.Lock()
				a.state.Progress = p
				a.mu.Unlock()
			}
		}
	}}
	cmd.Stdout = parser
	cmd.Stderr = io.MultiWriter(&stderr, parser)
	if err := cmd.Start(); err != nil {
		fail("Erro ao iniciar o yt-dlp: " + err.Error())
		return
	}
	waitErr := cmd.Wait()
	if waitErr != nil {
		if ctx.Err() != nil {
			fail("Tempo esgotado no download (45 min).")
			return
		}
		msg := lastLine(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		fail("Falha no download: " + truncate(msg, 300))
		return
	}

	inputPath := ""
	if b, err := os.ReadFile(a.manifestPath); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			l = strings.TrimSpace(l)
			if l != "" {
				inputPath = l
				break
			}
		}
	}
	if inputPath == "" || !fileExists(inputPath) {
		inputPath = newestFile(a.downloadsDir)
	}
	if inputPath == "" || !fileExists(inputPath) {
		fail("O download terminou, mas não encontrei o arquivo de vídeo.")
		return
	}

	dur := 0.0
	if p, err := a.probeDuration(inputPath); err == nil && p > 0 {
		dur = p
	}

	a.mu.Lock()
	a.currentInput = inputPath
	a.state.Duration = dur
	a.state.Busy = false
	a.state.Phase = "idle"
	a.state.Progress = 100
	a.state.Status = "Vídeo baixado. Defina o início e o fim do corte."
	a.state.Error = ""
	a.mu.Unlock()
}

func (a *app) handleCut(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "origem não permitida", http.StatusForbidden)
		return
	}
	var req struct {
		Start float64 `json:"start"`
		End   float64 `json:"end"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pedido inválido"})
		return
	}
	if math.IsNaN(req.Start) || math.IsInf(req.Start, 0) || math.IsNaN(req.End) || math.IsInf(req.End, 0) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tempos inválidos."})
		return
	}
	if req.Start < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "O início não pode ser negativo."})
		return
	}
	if req.End <= req.Start {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "O fim precisa ser maior que o início."})
		return
	}
	if a.ffmpegPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ffmpeg.exe não encontrado na pasta do programa."})
		return
	}

	a.mu.Lock()
	if a.currentInput == "" {
		a.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Baixe um vídeo primeiro."})
		return
	}
	if a.state.Busy {
		a.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Já existe uma tarefa em andamento. Espere terminar."})
		return
	}
	if a.state.Duration > 0 && req.End > a.state.Duration+0.15 {
		d := a.state.Duration
		a.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("O fim passa da duração do vídeo (%s).", formatTime(d))})
		return
	}
	if a.state.Duration > 0 && req.End > a.state.Duration {
		req.End = a.state.Duration
	}
	a.state.Busy = true
	a.state.Phase = "cut"
	a.state.Progress = 0
	a.state.Status = "Cortando o vídeo..."
	a.state.Error = ""
	a.state.Last = "cut"
	a.mu.Unlock()

	go a.runCut(req.Start, req.End)
	writeJSON(w, http.StatusAccepted, map[string]string{"ok": "iniciado"})
}

func (a *app) runCut(start, end float64) {
	fail := func(msg string) {
		a.mu.Lock()
		a.state.Busy = false
		a.state.Phase = "idle"
		a.state.Error = msg
		a.state.Status = "Não foi possível cortar."
		a.mu.Unlock()
	}

	a.mu.Lock()
	input := a.currentInput
	a.mu.Unlock()
	base := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	outName := fmt.Sprintf("%s_corte_%s-%s.mp4", base, formatTimeCompact(start), formatTimeCompact(end))
	outPath := filepath.Join(a.cutsDir, outName)
	dur := end - start
	if dur <= 0 {
		fail("Trecho inválido.")
		return
	}

	args := []string{
		"-hide_banner", "-nostdin", "-y",
		"-ss", strconv.FormatFloat(start, 'f', 3, 64),
		"-i", input,
		"-t", strconv.FormatFloat(dur, 'f', 3, 64),
		"-map", "0:v:0?", "-map", "0:a:0?",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "20", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "192k",
		"-movflags", "+faststart",
		"-progress", "pipe:1", "-nostats",
		outPath,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.ffmpegPath, args...)
	cmd.Env = a.envWithTools()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fail("Erro ao iniciar o FFmpeg: " + err.Error())
		return
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		fail("Erro ao iniciar o FFmpeg: " + err.Error())
		return
	}
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "out_time_ms=") || strings.HasPrefix(line, "out_time_us=") {
			v := strings.TrimSpace(line[strings.Index(line, "=")+1:])
			if us, err := strconv.ParseFloat(v, 64); err == nil {
				p := (us / 1e6) / dur * 100
				p = math.Max(0, math.Min(99, p))
				a.mu.Lock()
				a.state.Progress = p
				a.mu.Unlock()
			}
		}
	}
	waitErr := cmd.Wait()
	if waitErr != nil {
		if ctx.Err() != nil {
			_ = os.Remove(outPath)
			fail("Tempo esgotado no corte (30 min).")
			return
		}
		msg := lastLine(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		_ = os.Remove(outPath)
		fail("Falha no corte: " + truncate(msg, 300))
		return
	}
	if !fileExists(outPath) {
		fail("O FFmpeg terminou, mas o arquivo de saída não foi encontrado.")
		return
	}

	a.mu.Lock()
	a.lastOutput = outPath
	a.state.Busy = false
	a.state.Phase = "idle"
	a.state.Progress = 100
	a.state.Status = "Corte pronto! O arquivo foi salvo no seu computador."
	a.state.Error = ""
	a.mu.Unlock()
}

func (a *app) handleVideo(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	p := a.currentInput
	a.mu.Unlock()
	if p == "" || !fileExists(p) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, p)
}

func (a *app) handleOutput(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	p := a.lastOutput
	a.mu.Unlock()
	if p == "" || !fileExists(p) {
		http.NotFound(w, r)
		return
	}
	name := filepath.Base(p)
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(name))
	http.ServeFile(w, r, p)
}

func (a *app) probeDuration(path string) (float64, error) {
	if a.ffprobePath == "" {
		return 0, errors.New("ffprobe ausente")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.ffprobePath,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		path,
	)
	cmd.Env = a.envWithTools()
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}

// lineParser divide a saída do processo em linhas e chama fn para cada uma.
type lineParser struct {
	mu  sync.Mutex
	buf []byte
	fn  func(string)
}

func (l *lineParser) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf = append(l.buf, p...)
	for {
		i := bytes.IndexByte(l.buf, '\n')
		if i < 0 {
			break
		}
		line := strings.TrimSpace(string(l.buf[:i]))
		l.buf = l.buf[i+1:]
		if line != "" && l.fn != nil {
			l.fn(line)
		}
	}
	return len(p), nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func newestFile(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var best string
	var bestTime time.Time
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".mp4", ".mkv", ".webm", ".mov":
		default:
			continue
		}
		if info.ModTime().After(bestTime) {
			bestTime = info.ModTime()
			best = filepath.Join(dir, e.Name())
		}
	}
	return best
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if t := strings.TrimSpace(lines[i]); t != "" {
			return t
		}
	}
	return ""
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func formatTime(sec float64) string {
	tenths := int(math.Round(math.Max(0, sec) * 10))
	m := tenths / 600
	rem := tenths % 600
	return fmt.Sprintf("%02d:%02d.%d", m, rem/10, rem%10)
}

func formatTimeCompact(sec float64) string {
	tenths := int(math.Round(math.Max(0, sec) * 10))
	m := tenths / 600
	rem := tenths % 600
	return fmt.Sprintf("%dm%02ds%d", m, rem/10, rem%10)
}
