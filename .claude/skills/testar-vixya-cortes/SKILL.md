---
name: testar-vixya-cortes
description: Testa o Vixya Cortes na VPS sem Windows — guarda de docs, go vet, build Linux da mesma fonte, servidor local com yt-dlp falso e vídeo de 2 s, corte 0,5–1,2 s = 0,700 s, validações e limpeza. Usar antes de publicar mudança em main.go ou web/index.html, ou depois de mexer no fluxo. Não usar para mudança só de docs/skills/scripts (rode só scripts/guarda_docs.py) nem para tentar baixar do YouTube pela VPS (bloqueado; IMPOSSIVEL.md).
---

# Testar — Vixya Cortes

Fonte da verdade: `AGENTS.md` §3, `PROTOCOLO_VPS.md`, `IMPOSSIVEL.md`. O `.exe` Windows não roda na VPS (sem Wine) e o YouTube bloqueia o IP da VPS; o teste funcional usa a build Linux da mesma fonte e um yt-dlp falso. O teste final da interface é no Windows do dono.

## 0. Portão
- Mudança só de documentação, skills ou scripts? → `python3 scripts/guarda_docs.py` e fim.
- Antes de qualquer comando pesado: `free -h` (pelo menos ~1,5 GB disponíveis) e nada de build/FFmpeg rodando. Um comando pesado por vez; nada de sub-agentes.
- Tudo em `/tmp/opencode/vtest`; apagar no fim (`PROTOCOLO_VPS.md` §3).

## 1. Estático e build
1. `python3 scripts/guarda_docs.py` → "ok"; `gofmt -l main.go` → vazio.
2. Toolchain Go 1.23 em `/tmp/opencode/vtest/go` (baixar o tarball linux-amd64 e extrair; apagar depois). `GOCACHE=/tmp/opencode/vtest/gocache go vet ./...` e build Linux:
   `GOCACHE=/tmp/opencode/vtest/gocache go build -o /tmp/opencode/vtest/vixyacortes-linux .`
3. Cross-compile Windows: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o /tmp/opencode/vtest/VixyaCortes.exe .`; `file` tem de mostrar `PE32+ ... x86-64 ... MS Windows`.
4. JS: extrair o conteúdo de `<script>` de `web/index.html` para um `.js` em `/tmp` e rodar `node --check` (sem saída).

## 2. Teste funcional (yt-dlp falso + vídeo de 2 s)
1. Pastas: `/tmp/opencode/vtest/fake` (binário Linux, symlinks de `ffmpeg`/`ffprobe` lidos de `/root/vixya/bin/` se existirem, e um `yt-dlp` falso) e `/tmp/opencode/vtest/home`.
2. O `yt-dlp` falso (script bash) copia um `sample.mp4` de 2 s para `$HOME/Videos/VixyaCortes/downloads/sample.mp4`, imprime `download:  50.0%` e `download: 100.0%` e escreve o caminho no arquivo passado em `--print-to-file after_move:filepath <manifest>`. Use `/bin/mkdir` e `/bin/cp` absolutos: com o PATH reduzido ao da pasta de teste, `mkdir`/`cp` não são achados.
3. Gerar o vídeo de teste (2 s, 160×90, H.264+AAC) com `nice -n 19 /root/vixya/bin/ffmpeg -hide_banner -loglevel error -y -f lavfi -i testsrc2=size=160x90:rate=10:duration=2 -f lavfi -i sine=frequency=440:duration=2 -c:v libx264 -preset ultrafast -crf 30 -c:a aac -b:a 64k /tmp/opencode/vtest/sample.mp4`.
4. Subir o servidor com ambiente limpo (sem Node/Deno no PATH) em segundo plano, com log:
   `env -i PATH=/tmp/opencode/vtest/fake HOME=/tmp/opencode/vtest/home /tmp/opencode/vtest/fake/vixyacortes-linux --no-browser --port 47824 > /tmp/opencode/vtest/server.log 2>&1 &`
5. Conferir, nesta ordem (curl):
   - `GET /api/state` → `tools_ok: true`, `busy: false`;
   - `POST /api/download` com `https://example.com/x` → erro de link inválido;
   - `POST /api/download` com `confirm: false` → erro de confirmação;
   - `POST /api/download` com `{"url":"https://youtu.be/abc","confirm":true,"browser":"chrome"}` → 200 `{"ok":"iniciado"}`; aguardar e ver `has_input: true`, `duration: 2`, `error: ""`; nos argumentos do yt-dlp falso tem de aparecer `--cookies-from-browser chrome`;
   - `POST /api/cut` com `{"start":0.5,"end":1.2}` → 200; aguardar `has_output: true`; `ffprobe` do MP4 gerado tem de dar `duration=0.700000` e streams H.264 + AAC;
   - `POST /api/cut` com `end: 9` → erro "O fim passa da duração do vídeo";
   - `GET /api/output` → HTTP 200 com o tamanho do MP4;
   - `GET /` → 200 e contém "Vixya Cortes".
6. Teste do caminho real de erro (opcional, pesado só em rede): usar o `yt-dlp` real com o link de teste curto; na VPS deve responder erro de bot check e o programa tem de mostrar `error` amigável, sem travar.

## 3. Limpeza e relatório
- Matar o servidor de teste por PID, apagar `/tmp/opencode/vtest` inteiro; conferir que não sobrou `vixyacortes` nem `yt-dlp` rodando e a memória (`free -h`).
- Relatar em poucas linhas: estático/build (ok ou não), resultados do corte (duração exata), erros encontrados e o que não deu para conferir (Windows real/YouTube real na VPS).

## Nunca
- Rodar dois comandos pesados juntos, sub-agente ou deixar `/tmp/opencode/vtest` para trás.
- Tocar em `/root/trading*`, `/root/vixya`, `/root/vixya_app` ou `/opt/vixya` (os symlinks de leitura do FFmpeg são a única exceção).
- Insistir no download real pela VPS (bloqueio de IP; ver `IMPOSSIVEL.md`).
