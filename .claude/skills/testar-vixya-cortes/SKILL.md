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
2. O `yt-dlp` falso (script bash) copia um `sample.mp4` de 2 s para `$HOME/Videos/VixyaCortes/downloads/sample.mp4`, imprime `download:  50.0%|00:01|1.0MiB/s` e `download: 100.0%|00:00|1.0MiB/s` (o `|` alimenta ETA/velocidade) e escreve o caminho no arquivo passado em `--print-to-file after_move:filepath <manifest>`. Para testar cancelamento, se o link contiver `https://youtu.be/slow`, imprimir `download:  10.0%|00:20|1.0MiB/s` e terminar com `exec /bin/sleep 20` (o `exec` deixa o `context` matar o processo na hora; sem ele o filho segura o pipe e o timeout estoura). Use `/bin/mkdir`, `/bin/cp` e `/bin/sleep` absolutos: com o PATH reduzido ao da pasta de teste, os comandos externos não são achados.
3. Gerar o vídeo de teste (2 s, 160×90, H.264+AAC) com `nice -n 19 /root/vixya/bin/ffmpeg -hide_banner -loglevel error -y -f lavfi -i testsrc2=size=160x90:rate=10:duration=2 -f lavfi -i sine=frequency=440:duration=2 -c:v libx264 -preset ultrafast -crf 30 -c:a aac -b:a 64k /tmp/opencode/vtest/sample.mp4`.
4. Subir o servidor com ambiente limpo (sem Node/Deno no PATH) em segundo plano, com log:
   `env -i PATH=/tmp/opencode/vtest/fake HOME=/tmp/opencode/vtest/home /tmp/opencode/vtest/fake/vixyacortes-linux --no-browser --port 47824 > /tmp/opencode/vtest/server.log 2>&1 &`
5. Conferir, nesta ordem (curl ou Python):
   - `GET /api/state` → `version` igual ao `appVersion`, `tools_ok: true`, `busy: false`, `history: []`;
   - `POST /api/download` com `https://example.com/x` → 400 erro de link inválido;
   - `POST /api/download` com `confirm: false` → 400 erro de confirmação;
   - `POST /api/download` com `{"url":"https://youtu.be/abc","confirm":true,"browser":"chrome"}` → 202; aguardar e ver `has_input: true`, `duration: 2`, `error: ""`, `history[0]` com `kind: "download"`, `name: "sample.mp4"` e `history.json` gravado; nos argumentos do yt-dlp falso tem de aparecer `--cookies-from-browser chrome` e `%(progress._eta_str)s`;
   - `POST /api/cut` com `{"start":0.5,"end":1.2}` → 202; aguardar `has_output: true`; `ffprobe` do MP4 gerado tem de dar `duration=0.700000` e streams H.264 + AAC; `history[0]` vira `kind: "cut"`;
   - `GET /api/output?name=<output_name>` e `GET /api/output` → HTTP 200;
   - `POST /api/select` com `{"name":"sample.mp4"}` → 200 e estado com `has_input: true` e status "Vídeo selecionado";
   - `POST /api/open-folder` → 200 com um `xdg-open` falso na pasta de teste (que só registra o argumento num arquivo; conferir depois de alguns ms, a abertura é assíncrona);
   - `POST /api/cut` com `end: 9` → 400 "O fim passa da duração do vídeo";
   - `POST /api/download` com `https://youtu.be/slow` → 202; com `busy: true` e `eta: "00:20"`, `POST /api/cancel` → 200; aguardar `busy: false` e erro "Cancelado pelo usuário.";
   - `POST /api/update-ytdlp` (opcional; ~40 MB no Linux e baixa da internet) → 200 com `size > 0` e o binário `--version` respondendo; por baixo ele sobrescreve o `yt-dlp` da pasta de teste;
   - `GET /` → 200 e contém "Recentes", "Atualizar yt-dlp" e "timeline".
   - IDs: conferir por script que todo `$("id")` do JS existe em algum `id="..."` do HTML.
6. Teste do caminho real de erro (opcional, pesado só em rede): usar o `yt-dlp` real com o link de teste curto; na VPS deve responder erro de bot check e o programa tem de mostrar `error` amigável, sem travar.

## 2b. Testes da v1.2.0 (capítulos, miniaturas, fila, formatos, atalhos, idioma)
- **Vídeo de teste 960×540 (2 s)** para permitir testar a redução para 480p; o `yt-dlp` falso grava também `sample.info.json` com `{"chapters":[{"start_time":0.0,"end_time":1.0,"title":"Intro"},{"start_time":1.0,"end_time":2.0,"title":"Acessorio A"}]}` (use `/bin/cat` absoluto ou `printf`). Depois do download: `state.chapters` tem 2 itens, o `history[0].chapters` também, e `sample.info.json` some.
- **Miniaturas:** `GET /api/thumbs` devolve `count` (esperado 12 para 2 s) e `GET /api/thumb?i=1` responde 200 com JPEG.
- **MP3 + pasta/nome:** `POST /api/cut` com `items:[{start:0.5,end:1.2}]`, `folder` absoluto criado ou a criar, `filename:"meu corte"`, `format:"mp3"`, `height:0` → arquivo `.../meu corte.mp3`; `ffprobe` só áudio mp3, duração ~0,73 s (padding do encoder; tolerância ~0,06), `output_width == 0`, `output_size > 0`, `/api/output?name=...` e `/api/output?inline=1` 200.
- **Fila + 480p:** `items:[{0.2,0.7},{1.0,1.5}]`, `filename:"lote"`, `format:"mp4"`, `height:480` → `lote_1.mp4` e `lote_2.mp4` na pasta padrão, ambos 854×480 e 0,5 s; status "Cortes prontos!", `history[0]`/`[1]` com os dois, `output_name` = último; `end` além da duração e `folder` relativo → 400.
- **Histórico/vídeo local/seletores:** `POST /api/select {"name":"sample.mp4"}` restaura `has_input` e os 2 capítulos; criar um `zenity` falso na pasta de teste (se `--directory` → pasta, senão → caminho do `sample.mp4`) e conferir `/api/pick-folder` e `/api/pick-video` (status "Vídeo do PC…", `history[0].kind == "local"`).
- **Log/cancelar:** `GET /api/log` contém "download ok" e "corte ok"; `POST /api/download` com `https://youtu.be/slow` (mock com `exec /bin/sleep`) mostra `eta`/`speed`, e `/api/cancel` leva a "Cancelado pelo usuário.".
- **Estático:** `go vet`/build Linux e Windows (o `.syso` precisa estar no repo; `go-winres extract` ou `file` confirmam PE32+); `node --check` no `<script>`; todo `$("id")` existe em `id="..."`; `scripts/guarda_docs.py` ok. O teste da interface (clique/arrastar/idioma) fica para o Windows.

## 3. Limpeza e relatório
- Matar o servidor de teste por PID, apagar `/tmp/opencode/vtest` inteiro; conferir que não sobrou `vixyacortes` nem `yt-dlp` rodando e a memória (`free -h`).
- Relatar em poucas linhas: estático/build (ok ou não), resultados do corte (duração exata), histórico/cancelar/atalhos, erros encontrados e o que não deu para conferir (interface no Windows real/YouTube real na VPS).

## Nunca
- Rodar dois comandos pesados juntos, sub-agente ou deixar `/tmp/opencode/vtest` para trás.
- Tocar em `/root/trading*`, `/root/vixya`, `/root/vixya_app` ou `/opt/vixya` (os symlinks de leitura do FFmpeg são a única exceção).
- Insistir no download real pela VPS (bloqueio de IP; ver `IMPOSSIVEL.md`).
