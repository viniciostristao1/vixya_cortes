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
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web/index.html
var webIndex []byte

const (
	appVersion      = "1.2.1"
	historyLimit    = 50
	thumbsCount     = 12
	minFreeDownload = 300 << 20 // 300 MiB antes de baixar
	minFreeCut      = 100 << 20 // 100 MiB antes de cortar
)

type Chapter struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Title string  `json:"title"`
}

type HistoryItem struct {
	Kind     string    `json:"kind"`
	Name     string    `json:"name"`
	Path     string    `json:"path,omitempty"`
	Time     string    `json:"time"`
	Size     int64     `json:"size"`
	Chapters []Chapter `json:"chapters,omitempty"`
}

type State struct {
	Busy           bool          `json:"busy"`
	Phase          string        `json:"phase"`
	Progress       float64       `json:"progress"`
	Status         string        `json:"status"`
	Error          string        `json:"error"`
	ETA            string        `json:"eta"`
	Speed          string        `json:"speed"`
	HasInput       bool          `json:"has_input"`
	InputName      string        `json:"input_name"`
	URL            string        `json:"url"`
	Duration       float64       `json:"duration"`
	Chapters       []Chapter     `json:"chapters"`
	CutsDir        string        `json:"cuts_dir"`
	HasOutput      bool          `json:"has_output"`
	OutputName     string        `json:"output_name"`
	OutputPath     string        `json:"output_path"`
	OutputSize     int64         `json:"output_size"`
	OutputDuration float64       `json:"output_duration"`
	OutputWidth    int           `json:"output_width"`
	OutputHeight   int           `json:"output_height"`
	ToolsOK        bool          `json:"tools_ok"`
	ToolsError     string        `json:"tools_error"`
	Last           string        `json:"last"`
	Version        string        `json:"version"`
	History        []HistoryItem `json:"history"`
}

type app struct {
	mu           sync.Mutex
	state        State
	baseDir      string
	downloadsDir string
	cutsDir      string
	thumbsDir    string
	exeDir       string
	ytdlpPath    string
	ffmpegPath   string
	ffprobePath  string
	currentInput string
	lastOutput   string
	manifestPath string
	historyPath  string
	logPath      string
	history      []HistoryItem
	cancel       context.CancelFunc
	jobStart     time.Time
}

type mediaInfo struct {
	Duration float64
	Width    int
	Height   int
	Size     int64
}

type cutRange struct {
	Start float64
	End   float64
}

func main() {
	noBrowser := flag.Bool("no-browser", false, "não abrir o navegador automaticamente")
	portFlag := flag.Int("port", 0, "porta local (0 = automática)")
	minimized := flag.Bool("minimized", false, "iniciar com a janela do console minimizada")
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
		thumbsDir:    filepath.Join(baseDir, "thumbs"),
		exeDir:       exeDir,
		manifestPath: filepath.Join(baseDir, "ultimo_download.txt"),
		historyPath:  filepath.Join(baseDir, "history.json"),
		logPath:      filepath.Join(baseDir, "vixya_cortes.log"),
	}
	a.loadHistory()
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
	mux.HandleFunc("/api/cancel", a.handleCancel)
	mux.HandleFunc("/api/select", a.handleSelect)
	mux.HandleFunc("/api/open-folder", a.handleOpenFolder)
	mux.HandleFunc("/api/update-ytdlp", a.handleUpdateYtdlp)
	mux.HandleFunc("/api/thumbs", a.handleThumbs)
	mux.HandleFunc("/api/thumb", a.handleThumb)
	mux.HandleFunc("/api/pick-folder", a.handlePickFolder)
	mux.HandleFunc("/api/pick-video", a.handlePickVideo)
	mux.HandleFunc("/api/log", a.handleLog)

	srv := &http.Server{Handler: mux}
	fmt.Printf("Vixya Cortes %s\n", appVersion)
	fmt.Printf("Aberto em: %s\n", uiURL)
	fmt.Printf("Pasta de trabalho: %s\n", baseDir)
	fmt.Println("Feche esta janela para encerrar.")
	a.logf("inicio v%s em %s", appVersion, uiURL)
	if !*noBrowser {
		openBrowser(uiURL)
	}
	if *minimized {
		minimizeConsole()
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

func (a *app) logf(format string, args ...any) {
	line := fmt.Sprintf("[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
	if f, err := os.OpenFile(a.logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

func (a *app) loadHistory() {
	b, err := os.ReadFile(a.historyPath)
	if err != nil {
		return
	}
	var h []HistoryItem
	if json.Unmarshal(b, &h) == nil {
		if len(h) > historyLimit {
			h = h[:historyLimit]
		}
		a.history = h
	}
}

// pushHistoryLocked exige a.mu travado. Mantém o mais recente no topo e grava em disco.
func (a *app) pushHistoryLocked(kind, name, path string, chapters []Chapter) {
	size := int64(0)
	if path != "" {
		if st, err := os.Stat(path); err == nil {
			size = st.Size()
		}
	}
	var ch []Chapter
	if len(chapters) > 0 {
		ch = append([]Chapter(nil), chapters...)
	}
	item := HistoryItem{Kind: kind, Name: name, Path: path, Time: time.Now().Format("02/01 15:04"), Size: size, Chapters: ch}
	out := []HistoryItem{item}
	for _, h := range a.history {
		if h.Kind == kind && h.Name == name {
			continue
		}
		out = append(out, h)
	}
	if len(out) > historyLimit {
		out = out[:historyLimit]
	}
	a.history = out
	if b, err := json.MarshalIndent(a.history, "", "  "); err == nil {
		_ = os.WriteFile(a.historyPath, b, 0o644)
	}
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
	s.CutsDir = a.cutsDir
	s.HasInput = a.currentInput != ""
	if s.HasInput {
		s.InputName = filepath.Base(a.currentInput)
	}
	s.HasOutput = a.lastOutput != ""
	if s.HasOutput {
		s.OutputName = filepath.Base(a.lastOutput)
		s.OutputPath = a.lastOutput
	}
	s.Chapters = append([]Chapter(nil), a.state.Chapters...)
	s.History = append([]HistoryItem(nil), a.history...)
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
	if free, err := freeDiskBytes(a.downloadsDir); err == nil && free < minFreeDownload {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Pouco espaço em disco para baixar (%s livres; libere espaço).", fmtSize(free))})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	a.mu.Lock()
	if a.state.Busy {
		a.mu.Unlock()
		cancel()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Já existe uma tarefa em andamento. Espere terminar."})
		return
	}
	a.state.Busy = true
	a.state.Phase = "download"
	a.state.Progress = 0
	a.state.Status = "Baixando vídeo..."
	a.state.Error = ""
	a.state.ETA = ""
	a.state.Speed = ""
	a.state.URL = u
	a.state.Last = "download"
	a.lastOutput = ""
	a.state.OutputSize = 0
	a.state.OutputDuration = 0
	a.state.OutputWidth = 0
	a.state.OutputHeight = 0
	a.cancel = cancel
	a.jobStart = time.Now()
	a.mu.Unlock()

	a.logf("download inicio url=%s browser=%s", u, browser)
	go a.runDownload(ctx, cancel, u, browser)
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

func cleanField(s string) string {
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	if s == "" || low == "none" || low == "n/a" || low == "na" || low == "unknown" || strings.Contains(low, "unknown") {
		return ""
	}
	return s
}

func formatETA(sec float64) string {
	if sec < 1 {
		return "quase lá"
	}
	if sec < 60 {
		return fmt.Sprintf("%.0fs", math.Ceil(sec))
	}
	total := int(math.Ceil(sec))
	return fmt.Sprintf("%dm%02ds", total/60, total%60)
}

func fmtSize(bytes uint64) string {
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.0f KB", float64(bytes)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(bytes)/1024/1024)
}

func isCanceled(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.Canceled)
}

func (a *app) cleanupPartials() {
	entries, err := os.ReadDir(a.downloadsDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		low := strings.ToLower(e.Name())
		if strings.HasSuffix(low, ".part") || strings.HasSuffix(low, ".ytdl") || strings.HasSuffix(low, ".info.json") {
			_ = os.Remove(filepath.Join(a.downloadsDir, e.Name()))
		}
	}
}

func parseChapters(inputPath string) []Chapter {
	infoPath := strings.TrimSuffix(inputPath, filepath.Ext(inputPath)) + ".info.json"
	b, err := os.ReadFile(infoPath)
	if err != nil {
		return nil
	}
	_ = os.Remove(infoPath)
	var info struct {
		Chapters []struct {
			StartTime float64 `json:"start_time"`
			EndTime   float64 `json:"end_time"`
			Title     string  `json:"title"`
		} `json:"chapters"`
	}
	if json.Unmarshal(b, &info) != nil || len(info.Chapters) == 0 {
		return nil
	}
	out := make([]Chapter, 0, len(info.Chapters))
	for _, c := range info.Chapters {
		if c.EndTime > c.StartTime {
			out = append(out, Chapter{Start: c.StartTime, End: c.EndTime, Title: strings.TrimSpace(c.Title)})
		}
	}
	return out
}

func (a *app) runDownload(ctx context.Context, cancel context.CancelFunc, rawURL, browser string) {
	defer cancel()
	finish := func(status, errMsg string) {
		a.mu.Lock()
		a.state.Busy = false
		a.state.Phase = "idle"
		a.state.Error = errMsg
		a.state.Status = status
		a.state.ETA = ""
		a.state.Speed = ""
		a.cancel = nil
		a.mu.Unlock()
	}

	_ = os.Remove(a.manifestPath)
	args := []string{
		"--no-playlist",
		"--no-warnings",
		"--newline",
		"--progress",
		"--progress-template", "download:%(progress._percent_str)s|%(progress._eta_str)s|%(progress._speed_str)s",
		"--print-to-file", "after_move:filepath", a.manifestPath,
		"--write-info-json",
		"--windows-filenames",
		"-f", "bv*[height<=1080][ext=mp4]+ba[ext=m4a]/b[ext=mp4]/best",
		"-o", filepath.Join(a.downloadsDir, "%(title).80s [%(id)s].%(ext)s"),
	}
	if browser != "" {
		args = append(args, "--cookies-from-browser", browser)
	}
	args = append(args, rawURL)
	cmd := exec.CommandContext(ctx, a.ytdlpPath, args...)
	cmd.Dir = a.downloadsDir
	cmd.Env = a.envWithTools()
	var stderr bytes.Buffer
	parser := &lineParser{fn: func(line string) {
		if !strings.HasPrefix(line, "download:") {
			return
		}
		rest := strings.TrimPrefix(line, "download:")
		parts := strings.SplitN(rest, "|", 3)
		pct := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(parts[0]), "%"))
		p, err := strconv.ParseFloat(pct, 64)
		if err != nil {
			return
		}
		p = math.Max(0, math.Min(100, p))
		eta := ""
		speed := ""
		if len(parts) > 1 {
			eta = cleanField(parts[1])
		}
		if len(parts) > 2 {
			speed = cleanField(parts[2])
		}
		a.mu.Lock()
		a.state.Progress = p
		if eta != "" {
			a.state.ETA = eta
		} else if p > 0.5 {
			if elapsed := time.Since(a.jobStart).Seconds(); elapsed > 0 {
				a.state.ETA = formatETA(elapsed * (100 - p) / p)
			}
		}
		if speed != "" {
			a.state.Speed = speed
		}
		a.mu.Unlock()
	}}
	cmd.Stdout = parser
	cmd.Stderr = io.MultiWriter(&stderr, parser)
	if err := cmd.Start(); err != nil {
		a.logf("download erro ao iniciar: %v", err)
		finish("Não foi possível baixar.", "Erro ao iniciar o yt-dlp: "+err.Error())
		return
	}
	waitErr := cmd.Wait()
	if waitErr != nil {
		if ctx.Err() != nil {
			if isCanceled(ctx) {
				a.cleanupPartials()
				a.logf("download cancelado")
				finish("Tarefa cancelada.", "Cancelado pelo usuário.")
			} else {
				a.logf("download timeout")
				finish("Não foi possível baixar.", "Tempo esgotado no download (45 min).")
			}
			return
		}
		msg := lastLine(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		a.logf("download falhou: %s", truncate(stderr.String(), 2000))
		finish("Não foi possível baixar.", "Falha no download: "+truncate(msg, 300))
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
		finish("Não foi possível baixar.", "O download terminou, mas não encontrei o arquivo de vídeo.")
		return
	}

	chapters := parseChapters(inputPath)
	dur := 0.0
	if p, err := a.probeDuration(inputPath); err == nil && p > 0 {
		dur = p
	}
	a.logf("download ok: %s dur=%.2f chapters=%d", filepath.Base(inputPath), dur, len(chapters))

	a.mu.Lock()
	a.currentInput = inputPath
	a.lastOutput = ""
	a.state.Duration = dur
	a.state.Chapters = chapters
	a.state.Busy = false
	a.state.Phase = "idle"
	a.state.Progress = 100
	a.state.Status = "Vídeo baixado. Defina o início e o fim do corte."
	a.state.Error = ""
	a.state.ETA = ""
	a.state.Speed = ""
	a.cancel = nil
	a.pushHistoryLocked("download", filepath.Base(inputPath), inputPath, chapters)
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
		Start *float64 `json:"start"`
		End   *float64 `json:"end"`
		Items []struct {
			Start float64 `json:"start"`
			End   float64 `json:"end"`
		} `json:"items"`
		Folder   string `json:"folder"`
		Filename string `json:"filename"`
		Format   string `json:"format"`
		Height   int    `json:"height"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pedido inválido"})
		return
	}

	a.mu.Lock()
	if a.currentInput == "" {
		a.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Baixe ou escolha um vídeo primeiro."})
		return
	}
	if a.state.Busy {
		a.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Já existe uma tarefa em andamento. Espere terminar."})
		return
	}
	dur := a.state.Duration
	a.mu.Unlock()
	if a.ffmpegPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ffmpeg.exe não encontrado na pasta do programa."})
		return
	}

	var ranges []cutRange
	if len(req.Items) > 0 {
		if len(req.Items) > 50 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Muitos trechos na fila (máximo 50)."})
			return
		}
		for _, it := range req.Items {
			ranges = append(ranges, cutRange{Start: it.Start, End: it.End})
		}
	} else {
		if req.Start == nil || req.End == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Informe o início e o fim do corte."})
			return
		}
		ranges = append(ranges, cutRange{Start: *req.Start, End: *req.End})
	}
	for i := range ranges {
		st, en := ranges[i].Start, ranges[i].End
		if math.IsNaN(st) || math.IsInf(st, 0) || math.IsNaN(en) || math.IsInf(en, 0) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tempos inválidos."})
			return
		}
		if st < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "O início não pode ser negativo."})
			return
		}
		if en <= st {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "O fim precisa ser maior que o início."})
			return
		}
		if dur > 0 && en > dur+0.15 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("O fim passa da duração do vídeo (%s).", formatTime(dur))})
			return
		}
		if dur > 0 && en > dur {
			ranges[i].End = dur
		}
	}

	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "mp4"
	}
	if format != "mp4" && format != "mp3" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Formato inválido (use mp4 ou mp3)."})
		return
	}
	height := req.Height
	if height != 0 && height != 1080 && height != 720 && height != 480 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Resolução inválida (original, 1080p, 720p ou 480p)."})
		return
	}
	if format == "mp3" {
		height = 0
	}

	folder := strings.TrimSpace(req.Folder)
	if folder == "" {
		folder = a.cutsDir
	} else {
		if !filepath.IsAbs(folder) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "A pasta de saída precisa ser um caminho completo (ex.: C:\\Videos\\Cortes)."})
			return
		}
		folder = filepath.Clean(folder)
		if err := os.MkdirAll(folder, 0o755); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Não foi possível criar a pasta de saída: " + err.Error()})
			return
		}
	}
	if free, err := freeDiskBytes(folder); err == nil && free < minFreeCut {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Pouco espaço em disco para cortar (%s livres; libere espaço).", fmtSize(free))})
		return
	}
	userBase := sanitizeBaseName(req.Filename)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	a.mu.Lock()
	if a.state.Busy {
		a.mu.Unlock()
		cancel()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Já existe uma tarefa em andamento. Espere terminar."})
		return
	}
	a.state.Busy = true
	a.state.Phase = "cut"
	a.state.Progress = 0
	if len(ranges) == 1 {
		a.state.Status = "Cortando o vídeo..."
	} else {
		a.state.Status = fmt.Sprintf("Cortando 1 de %d...", len(ranges))
	}
	a.state.Error = ""
	a.state.ETA = ""
	a.state.Speed = ""
	a.state.Last = "cut"
	a.lastOutput = ""
	a.state.OutputSize = 0
	a.state.OutputDuration = 0
	a.state.OutputWidth = 0
	a.state.OutputHeight = 0
	a.cancel = cancel
	a.jobStart = time.Now()
	a.mu.Unlock()

	a.logf("corte inicio itens=%d formato=%s altura=%d pasta=%s nome=%q", len(ranges), format, height, folder, userBase)
	go a.runCutBatch(ctx, cancel, ranges, folder, userBase, format, height)
	writeJSON(w, http.StatusAccepted, map[string]string{"ok": "iniciado"})
}

func sanitizeBaseName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	low := strings.ToLower(s)
	for _, ext := range []string{".mp4", ".mp3"} {
		if strings.HasSuffix(low, ext) {
			s = s[:len(s)-len(ext)]
			break
		}
	}
	var b strings.Builder
	for _, r := range s {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			b.WriteRune('_')
		} else {
			b.WriteRune(r)
		}
	}
	s = strings.Trim(b.String(), " .")
	if s == "" || s == "." || s == ".." {
		return ""
	}
	if len([]rune(s)) > 120 {
		s = string([]rune(s)[:120])
	}
	return s
}

func buildOutName(baseInput, userBase string, start, end float64, idx, total int, ext string) string {
	if userBase != "" {
		if total > 1 {
			return fmt.Sprintf("%s_%d%s", userBase, idx+1, ext)
		}
		return userBase + ext
	}
	return fmt.Sprintf("%s_corte_%s-%s%s", baseInput, formatTimeCompact(start), formatTimeCompact(end), ext)
}

func uniquePath(dir, name string) string {
	p := filepath.Join(dir, name)
	if !fileExists(p) {
		return p
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; i < 1000; i++ {
		c := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
		if !fileExists(c) {
			return c
		}
	}
	return p
}

func (a *app) cutArgs(input, out string, start, end float64, format string, height, inputHeight int) []string {
	dur := end - start
	args := []string{
		"-hide_banner", "-nostdin", "-y",
		"-ss", strconv.FormatFloat(start, 'f', 3, 64),
		"-i", input,
		"-t", strconv.FormatFloat(dur, 'f', 3, 64),
	}
	if format == "mp3" {
		args = append(args, "-vn", "-c:a", "libmp3lame", "-b:a", "192k")
	} else {
		args = append(args, "-map", "0:v:0?", "-map", "0:a:0?")
		if height > 0 && inputHeight > height {
			args = append(args, "-vf", fmt.Sprintf("scale=-2:%d", height))
		}
		args = append(args, "-c:v", "libx264", "-preset", "veryfast", "-crf", "20", "-pix_fmt", "yuv420p",
			"-c:a", "aac", "-b:a", "192k", "-movflags", "+faststart")
	}
	args = append(args, "-progress", "pipe:1", "-nostats", out)
	return args
}

func (a *app) runFFmpegCut(ctx context.Context, args []string, itemDur float64, onProgress func(float64)) (stderr string, canceled bool, err error) {
	cmd := exec.CommandContext(ctx, a.ffmpegPath, args...)
	cmd.Env = a.envWithTools()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", false, err
	}
	var sb bytes.Buffer
	cmd.Stderr = &sb
	if err := cmd.Start(); err != nil {
		return "", false, err
	}
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "out_time_ms=") || strings.HasPrefix(line, "out_time_us=") {
			v := strings.TrimSpace(line[strings.Index(line, "=")+1:])
			if us, err := strconv.ParseFloat(v, 64); err == nil {
				done := us / 1e6
				if itemDur > 0 && onProgress != nil {
					onProgress(done)
				}
			}
		}
	}
	waitErr := cmd.Wait()
	if waitErr != nil {
		if ctx.Err() != nil {
			if isCanceled(ctx) {
				return sb.String(), true, nil
			}
			return sb.String(), false, context.DeadlineExceeded
		}
		return sb.String(), false, waitErr
	}
	return sb.String(), false, nil
}

func (a *app) runCutBatch(ctx context.Context, cancel context.CancelFunc, items []cutRange, folder, userBase, format string, height int) {
	defer cancel()
	finish := func(status, errMsg string) {
		a.mu.Lock()
		a.state.Busy = false
		a.state.Phase = "idle"
		a.state.Error = errMsg
		a.state.Status = status
		a.state.ETA = ""
		a.state.Speed = ""
		a.cancel = nil
		a.mu.Unlock()
	}
	a.mu.Lock()
	input := a.currentInput
	a.mu.Unlock()
	base := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	inInfo := a.probeVideoInfo(input)
	total := len(items)
	ext := ".mp4"
	if format == "mp3" {
		ext = ".mp3"
	}

	for idx, item := range items {
		if ctx.Err() != nil {
			if isCanceled(ctx) {
				finish("Tarefa cancelada.", "Cancelado pelo usuário.")
			} else {
				finish("Não foi possível cortar.", "Tempo esgotado no corte (60 min).")
			}
			return
		}
		outName := buildOutName(base, userBase, item.Start, item.End, idx, total, ext)
		outPath := uniquePath(folder, outName)
		itemDur := item.End - item.Start
		itemStart := time.Now()

		a.mu.Lock()
		if total > 1 {
			a.state.Status = fmt.Sprintf("Cortando %d de %d...", idx+1, total)
		} else {
			a.state.Status = "Cortando o vídeo..."
		}
		a.state.Progress = float64(idx) / float64(total) * 100
		a.state.ETA = ""
		a.state.Speed = ""
		a.mu.Unlock()

		args := a.cutArgs(input, outPath, item.Start, item.End, format, height, inInfo.Height)
		onProgress := func(done float64) {
			p := math.Max(0, math.Min(99, done/itemDur*100))
			overall := (float64(idx) + p/100) / float64(total) * 100
			elapsed := time.Since(itemStart).Seconds()
			etaStr := ""
			speed := ""
			if elapsed > 0.2 && done > 0.05 {
				etaStr = formatETA((itemDur - done) * (elapsed / done))
				speed = fmt.Sprintf("%.1fx", done/elapsed)
			}
			a.mu.Lock()
			a.state.Progress = overall
			a.state.ETA = etaStr
			a.state.Speed = speed
			a.mu.Unlock()
		}
		stderr, canceled, err := a.runFFmpegCut(ctx, args, itemDur, onProgress)
		if canceled {
			_ = os.Remove(outPath)
			a.logf("corte cancelado em %s", filepath.Base(outPath))
			finish("Tarefa cancelada.", "Cancelado pelo usuário.")
			return
		}
		if err != nil {
			_ = os.Remove(outPath)
			msg := lastLine(stderr)
			if errors.Is(err, context.DeadlineExceeded) {
				msg = "Tempo esgotado no corte (60 min)."
				a.logf("corte timeout: %s", msg)
				finish("Não foi possível cortar.", msg)
			} else {
				if msg == "" {
					msg = err.Error()
				}
				a.logf("corte falhou (%s): %s", filepath.Base(outPath), truncate(stderr, 2000))
				finish("Não foi possível cortar.", "Falha no corte: "+truncate(msg, 300))
			}
			return
		}
		if !fileExists(outPath) {
			finish("Não foi possível cortar.", "O FFmpeg terminou, mas o arquivo de saída não foi encontrado.")
			return
		}
		info := a.probeVideoInfo(outPath)
		a.logf("corte ok: %s dur=%.2f %dx%d size=%d", filepath.Base(outPath), info.Duration, info.Width, info.Height, info.Size)
		a.mu.Lock()
		a.lastOutput = outPath
		a.state.OutputSize = info.Size
		a.state.OutputDuration = info.Duration
		a.state.OutputWidth = info.Width
		a.state.OutputHeight = info.Height
		a.state.Progress = float64(idx+1) / float64(total) * 100
		if idx+1 < total {
			a.state.Progress = math.Min(a.state.Progress, 99)
		}
		a.pushHistoryLocked("cut", filepath.Base(outPath), outPath, nil)
		a.mu.Unlock()
	}

	status := "Corte pronto! O arquivo foi salvo no seu computador."
	if total > 1 {
		status = fmt.Sprintf("Cortes prontos! %d arquivos foram salvos no seu computador.", total)
	}
	finish(status, "")
	a.mu.Lock()
	a.state.Progress = 100
	a.mu.Unlock()
}

func (a *app) handleCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "origem não permitida", http.StatusForbidden)
		return
	}
	a.mu.Lock()
	if !a.state.Busy {
		a.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Nenhuma tarefa em andamento."})
		return
	}
	if a.cancel != nil {
		a.cancel()
		a.state.Status = "Cancelando..."
	}
	a.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]string{"ok": "cancelando"})
}

func (a *app) handleSelect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "origem não permitida", http.StatusForbidden)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pedido inválido"})
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) || filepath.Base(name) != name {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Arquivo inválido."})
		return
	}
	a.mu.Lock()
	if a.state.Busy {
		a.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Já existe uma tarefa em andamento. Espere terminar."})
		return
	}
	path := ""
	var chapters []Chapter
	for _, h := range a.history {
		if (h.Kind == "download" || h.Kind == "local") && h.Name == name {
			if h.Path != "" && fileExists(h.Path) {
				path = h.Path
				chapters = append([]Chapter(nil), h.Chapters...)
				break
			}
		}
	}
	a.mu.Unlock()
	if path == "" {
		path = filepath.Join(a.downloadsDir, name)
	}
	if !fileExists(path) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Arquivo não encontrado."})
		return
	}
	dur := 0.0
	if p, err := a.probeDuration(path); err == nil && p > 0 {
		dur = p
	}
	a.mu.Lock()
	a.currentInput = path
	a.lastOutput = ""
	a.state.Duration = dur
	a.state.Chapters = chapters
	a.state.Busy = false
	a.state.Phase = "idle"
	a.state.Error = ""
	a.state.ETA = ""
	a.state.Speed = ""
	a.state.Last = "download"
	a.state.Status = "Vídeo selecionado do histórico. Defina o início e o fim do corte."
	a.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]string{"ok": "selecionado"})
}

func (a *app) handlePickVideo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "origem não permitida", http.StatusForbidden)
		return
	}
	a.mu.Lock()
	if a.state.Busy {
		a.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Já existe uma tarefa em andamento. Espere terminar."})
		return
	}
	a.mu.Unlock()
	path, err := pickVideoDialog()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Não foi possível abrir o seletor de arquivos: " + err.Error()})
		return
	}
	path = strings.TrimSpace(path)
	if path == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": true})
		return
	}
	validExt := map[string]bool{".mp4": true, ".mkv": true, ".webm": true, ".mov": true, ".avi": true, ".m4v": true}
	if !validExt[strings.ToLower(filepath.Ext(path))] || !fileExists(path) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Escolha um arquivo de vídeo existente (mp4, mkv, webm, mov, avi, m4v)."})
		return
	}
	dur := 0.0
	if p, err := a.probeDuration(path); err == nil && p > 0 {
		dur = p
	}
	a.mu.Lock()
	a.currentInput = path
	a.lastOutput = ""
	a.state.Duration = dur
	a.state.Chapters = nil
	a.state.Busy = false
	a.state.Phase = "idle"
	a.state.Error = ""
	a.state.ETA = ""
	a.state.Speed = ""
	a.state.Last = "download"
	a.state.Status = "Vídeo do PC selecionado. Defina o início e o fim do corte."
	a.pushHistoryLocked("local", filepath.Base(path), path, nil)
	a.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": filepath.Base(path), "duration": dur})
}

func (a *app) handlePickFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "origem não permitida", http.StatusForbidden)
		return
	}
	path, err := pickFolderDialog()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Não foi possível abrir o seletor de pasta: " + err.Error()})
		return
	}
	path = strings.TrimSpace(path)
	if path == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": true})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": path})
}

func (a *app) handleOpenFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "origem não permitida", http.StatusForbidden)
		return
	}
	a.mu.Lock()
	dir := a.cutsDir
	if a.lastOutput != "" {
		if d := filepath.Dir(a.lastOutput); d != "" {
			dir = d
		}
	}
	a.mu.Unlock()
	_ = os.MkdirAll(dir, 0o755)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Não foi possível abrir a pasta: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "abrindo"})
}

func (a *app) handleUpdateYtdlp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "origem não permitida", http.StatusForbidden)
		return
	}
	a.mu.Lock()
	if a.state.Busy {
		a.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Espere a tarefa atual terminar antes de atualizar o yt-dlp."})
		return
	}
	target := a.ytdlpPath
	a.mu.Unlock()
	if target == "" || filepath.Dir(target) != a.exeDir {
		name := "yt-dlp"
		if runtime.GOOS == "windows" {
			name = "yt-dlp.exe"
		}
		target = filepath.Join(a.exeDir, name)
	}
	dlName := "yt-dlp_linux"
	switch runtime.GOOS {
	case "windows":
		dlName = "yt-dlp.exe"
	case "darwin":
		dlName = "yt-dlp_macos"
	}
	dlURL := "https://github.com/yt-dlp/yt-dlp/releases/latest/download/" + dlName
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(dlURL)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Falha ao baixar o yt-dlp: " + err.Error()})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": fmt.Sprintf("Falha ao baixar o yt-dlp: HTTP %d", resp.StatusCode)})
		return
	}
	tmp, err := os.CreateTemp(a.baseDir, "yt-dlp-*")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Não foi possível criar arquivo temporário: " + err.Error()})
		return
	}
	tmpName := tmp.Name()
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, 300*1024*1024))
	closeErr := tmp.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(tmpName)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Falha ao salvar o yt-dlp baixado."})
		return
	}
	if err := os.Rename(tmpName, target); err != nil {
		// Windows não sobrescreve no rename: guarda o antigo, troca e restaura se falhar.
		backup := target + ".old"
		_ = os.Remove(backup)
		if err2 := os.Rename(target, backup); err2 == nil {
			if err3 := os.Rename(tmpName, target); err3 != nil {
				_ = os.Rename(backup, target)
				_ = os.Remove(tmpName)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Não foi possível substituir o yt-dlp: " + err3.Error()})
				return
			}
			_ = os.Remove(backup)
		} else {
			_ = os.Remove(tmpName)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Não foi possível substituir o yt-dlp: " + err2.Error()})
			return
		}
	}
	_ = os.Chmod(target, 0o755)
	a.mu.Lock()
	a.ytdlpPath = target
	a.mu.Unlock()
	a.checkTools()
	a.logf("yt-dlp atualizado: %d bytes", n)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "size": n, "path": target})
}

func (a *app) handleThumbs(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	input := a.currentInput
	dur := a.state.Duration
	a.mu.Unlock()
	if input == "" || !fileExists(input) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Nenhum vídeo selecionado."})
		return
	}
	if a.ffmpegPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ffmpeg.exe não encontrado."})
		return
	}
	if dur <= 0 {
		if p, err := a.probeDuration(input); err == nil && p > 0 {
			dur = p
		}
	}
	if dur <= 0 {
		dur = 2
	}
	_ = os.MkdirAll(a.thumbsDir, 0o755)
	if entries, err := os.ReadDir(a.thumbsDir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "thumb_") {
				_ = os.Remove(filepath.Join(a.thumbsDir, e.Name()))
			}
		}
	}
	fps := float64(thumbsCount) / dur
	if fps > 30 {
		fps = 30
	}
	args := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-i", input,
		"-vf", fmt.Sprintf("fps=%.6f,scale=160:-2", fps),
		"-frames:v", strconv.Itoa(thumbsCount),
		"-q:v", "4",
		filepath.Join(a.thumbsDir, "thumb_%02d.jpg"),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.ffmpegPath, args...)
	cmd.Env = a.envWithTools()
	out, err := cmd.CombinedOutput()
	if err != nil {
		a.logf("thumbs falhou: %s", truncate(string(out), 1000))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Não foi possível gerar as miniaturas."})
		return
	}
	names := a.thumbFiles()
	urls := make([]string, 0, len(names))
	for i := range names {
		urls = append(urls, fmt.Sprintf("/api/thumb?i=%d&t=%d", i+1, time.Now().UnixNano()))
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(urls), "urls": urls})
}

func (a *app) thumbFiles() []string {
	entries, err := os.ReadDir(a.thumbsDir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasPrefix(n, "thumb_") && strings.HasSuffix(strings.ToLower(n), ".jpg") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	if len(names) > thumbsCount {
		names = names[:thumbsCount]
	}
	return names
}

func (a *app) handleThumb(w http.ResponseWriter, r *http.Request) {
	i, err := strconv.Atoi(r.URL.Query().Get("i"))
	if err != nil || i < 1 {
		http.NotFound(w, r)
		return
	}
	names := a.thumbFiles()
	if i > len(names) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(a.thumbsDir, names[i-1]))
}

func (a *app) handleLog(w http.ResponseWriter, r *http.Request) {
	b, err := os.ReadFile(a.logPath)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]string{"log": ""})
		return
	}
	if len(b) > 65536 {
		b = b[len(b)-65536:]
	}
	writeJSON(w, http.StatusOK, map[string]string{"log": string(b)})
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
	name := r.URL.Query().Get("name")
	var p string
	if name != "" {
		n := strings.TrimSpace(name)
		if n == "" || n == "." || n == ".." || strings.ContainsAny(n, `/\`) || filepath.Base(n) != n {
			http.Error(w, "arquivo inválido", http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		for _, h := range a.history {
			if h.Kind == "cut" && h.Name == n && h.Path != "" && fileExists(h.Path) {
				p = h.Path
				break
			}
		}
		a.mu.Unlock()
		if p == "" {
			p = filepath.Join(a.cutsDir, n)
		}
	} else {
		a.mu.Lock()
		p = a.lastOutput
		a.mu.Unlock()
	}
	if p == "" || !fileExists(p) {
		http.NotFound(w, r)
		return
	}
	base := filepath.Base(p)
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(base))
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

func (a *app) probeVideoInfo(path string) mediaInfo {
	info := mediaInfo{}
	if st, err := os.Stat(path); err == nil {
		info.Size = st.Size()
	}
	if a.ffprobePath == "" {
		return info
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.ffprobePath,
		"-v", "error",
		"-show_entries", "stream=width,height:format=duration",
		"-of", "json",
		path,
	)
	cmd.Env = a.envWithTools()
	out, err := cmd.Output()
	if err != nil {
		return info
	}
	var parsed struct {
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if json.Unmarshal(out, &parsed) == nil {
		if len(parsed.Streams) > 0 {
			info.Width = parsed.Streams[0].Width
			info.Height = parsed.Streams[0].Height
		}
		if d, err := strconv.ParseFloat(strings.TrimSpace(parsed.Format.Duration), 64); err == nil {
			info.Duration = d
		}
	}
	return info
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
