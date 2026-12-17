# AGENTS.md — Vixya Cortes (Windows)

Entrada única do projeto: regras, estado atual e referência. O `CLAUDE.md` só aponta para cá.

Ferramenta **local para Windows**: baixa um vídeo do YouTube no PC do dono e corta um trecho exato em minutos, segundos e décimos. É separada do Vixya de celular e do backend (pedido do dono, 2026-12-16): nada aqui toca `/root/vixya`, `/root/vixya_app`, `/root/trading` nem a VPS em produção.

Mapa: §0 ordem de leitura · §1 regras de ouro · §2 código, armadilhas e lógica central · §3 verificação · §4 versão e release · §5 pronto · §6 canal externo (não se aplica) · §7 estado atual · §8 referência.

## 0. Ordem de leitura
1. **Este `AGENTS.md` inteiro** (§0–§8).
2. **Ao abrir a sessão:** `git status -sb`, `git log -5` e o §7. É a memória entre sessões.
3. **A skill do pedido** (tabela abaixo), antes de agir.
4. [`APRENDIZADOS.md`](APRENDIZADOS.md): só as ~5 entradas do topo.
5. [`IMPOSSIVEL.md`](IMPOSSIVEL.md): antes de propor ou começar algo novo, para não repetir o que já não deu.
6. [`PROTOCOLO_VPS.md`](PROTOCOLO_VPS.md): antes de baixar toolchain, compilar, empacotar ou rodar teste na VPS.
7. O código da parte que vai tocar: `main.go` e `web/index.html`.

**Papéis dos docs:**
- `AGENTS.md`: regras, estado e referência.
- `README.md`: vitrine para quem chega; aponta para cá; sem estado volátil.
- `PROTOCOLO_VPS.md`: como rodar verificação e build sem sobrecarregar a VPS compartilhada.
- `APRENDIZADOS.md`: diário técnico (Causa, Feito, Validação); topo = mais recente; antigas para `docs/aprendizados/`.
- `ATUALIZACOES.md`: uma linha por versão visível; topo = mais recente.
- `IMPOSSIVEL.md`: o que se tentou e não deu, com o tipo (limite do modelo, limite real ou decisão do dono).
- `LEIA-ME.txt`: instruções curtas para o usuário dentro do `.zip` do Windows.
- `scripts/guarda_docs.py`: confere os docs e a versão.
- `scripts/conferir_release.sh`: confere o Release e o link fixo.

**Skills** (`.claude/skills/`; skill fora desta tabela é skill esquecida):

| Skill | Por que existe | Quando usar | Como operar | Fonte da verdade |
|---|---|---|---|---|
| [`testar-vixya-cortes`](.claude/skills/testar-vixya-cortes/SKILL.md) | O `.exe` Windows não roda na VPS; o teste real do YouTube é bloqueado lá | Antes de publicar mudança em `main.go` ou `web/index.html` | guarda → `go vet`/build Linux → servidor com yt-dlp falso e vídeo de 2 s → corte 0,5–1,2 s = 0,700 s → limpeza | §3, `PROTOCOLO_VPS.md`, `IMPOSSIVEL.md` |
| [`publicar-vixya-cortes`](.claude/skills/publicar-vixya-cortes/SKILL.md) | Publicar tem ordem fixa e o nome do asset já quebrou o link fixo | "pode executar" ou pedido de publicar versão nova | conferir → versão/docs → push → tag/release → workflow `Build Windows` → `conferir_release.sh` → link | §4 e §5 |

## 1. Regras de ouro
- **Só esta pasta** (`/root/vixya_cortes/`): o app de celular e o backend do Vixya ficam intocados (pedido do dono, 2026-12-16), o trading mexe com dinheiro real e os outros apps têm regras próprias.
- **Repositório público** (`viniciostristao1/vixya_cortes`): nada de segredo, token, chave ou caminho de chave em arquivo, commit ou texto.
- **Tudo roda no PC do dono.** A VPS só guarda o código, gera o pacote e hospeda o Release: não colocar downloader, FFmpeg nem backend na VPS; o dono não quer peso na VPS (pedido de 2026-12-16).
- **Publicar só com o "pode executar" do dono**, a cada vez; docs, skills e scripts vão direto com commit e push. O Release troca o link fixo que o dono usa (§4).
- **VPS:** seguir o [`PROTOCOLO_VPS.md`](PROTOCOLO_VPS.md). Nada de sub-agentes; um comando pesado por vez; ferramentas e zips de teste em `/tmp/opencode` e apagar no fim.
- **Pode reorganizar este repositório** (código e docs) desde que preserve o comportamento; a prova é a verificação do §3/§5. Não é o app de celular nem o backend do Vixya.
- **Conteúdo:** o programa só aceita link do YouTube, vídeo único, e pede confirmação de direito de uso; manter esse aviso e a opção de cookies do navegador.
- **As skills da tabela do §0** são o jeito de fazer as tarefas delas. Se divergirem deste arquivo, vale este arquivo, e a skill é corrigida na hora.

## 2. Código: convenções, armadilhas e lógica central
**Convenções** (conferidas no código em 2026-12-16):
- **Go 1.23**, biblioteca padrão apenas; `main.go` embute `web/index.html` com `//go:embed`.
- **Servidor local** em `127.0.0.1` com porta automática; abre o navegador em `http://127.0.0.1:<porta>/` (no Windows, `rundll32 url.dll,FileProtocolHandler`). Endpoints: `/api/state`, `/api/download`, `/api/cut` (aceita `start`/`end` ou `items` + `folder`/`filename`/`format`/`height`), `/api/video`, `/api/output` (aceita `?name=` e `?inline=1`), `/api/cancel`, `/api/select`, `/api/open-folder`, `/api/update-ytdlp`, `/api/thumbs`, `/api/thumb?i=N`, `/api/pick-folder`, `/api/pick-video`, `/api/log`.
- **Dados no PC:** `%USERPROFILE%\Videos\VixyaCortes\downloads`, `...\cortes` (ou pasta escolhida), `...\thumbs` (miniaturas), `...\history.json` (até 50 itens; `kind` `download`/`local`/`cut`; guarda `path` e `chapters`), `...\ultimo_download.txt` e `...\vixya_cortes.log`.
- **Ferramentas externas** ficam ao lado do `.exe`: `yt-dlp.exe`, `deno.exe`, `ffmpeg.exe`, `ffprobe.exe`; o PATH do processo inclui a pasta do executável.
- **Download:** `yt-dlp --no-playlist --windows-filenames --write-info-json -f "bv*[height<=1080][ext=mp4]+ba[ext=m4a]/b[ext=mp4]/best"`, com `--print-to-file after_move:filepath <manifest>`; cookies opcionais por `--cookies-from-browser chrome|edge|firefox`; `--progress-template "download:%(progress._percent_str)s|%(progress._eta_str)s|%(progress._speed_str)s"` alimenta progresso/ETA/velocidade. O `.info.json` é lido para capítulos (`chapters`) e apagado.
- **Interface (`web/index.html`):** timeline com miniaturas (`/api/thumbs`), capítulos, marcadores arrastáveis (`role=slider`, teclado), fila de cortes, prévia do trecho e do resultado, histórico com busca, atalhos (Espaço/I/O/setas), tema claro/escuro (`vc_theme`), idioma PT/EN (`vc_lang`, dicionário no JS), status com `aria-live`, barras `role=progressbar`; versão/rodapé vêm de `/api/state`.
- **Corte:** `ffmpeg -ss <início> -i <entrada> -t <duração>`; MP4: libx264/veryfast/crf 20 + AAC 192k + faststart, `-vf scale=-2:<altura>` só se a origem for maior que a altura pedida (0=original, 1080/720/480); MP3: `-vn -c:a libmp3lame -b:a 192k`. A reencodagem local garante precisão de 0,1 s. Fila = `items` no mesmo job, progresso geral, arquivos nomeados `nome_1.mp4`... ou automáticos.
- **Plataforma:** `disk_unix.go`/`disk_windows.go` (`freeDiskBytes`), `dialogs_windows.go`/`dialogs_other.go` (pastas/vídeo via PowerShell ou zenity), `minimize_windows.go`/`minimize_other.go` (`--minimized`), `rsrc_windows_amd64.syso` (ícone/versão do `.exe`, gerado por `scripts/gerar_syso.sh` com `go-winres`), `VixyaCortes-minimizado.bat`.
- **Texto da interface** em pt-BR dentro de `web/index.html`; sem dependências externas.
- **`main.go`:** `appVersion` é a fonte da versão (ex.: `"1.2.0"`). Mantenha igual ao topo do `ATUALIZACOES.md` e ao §7; o `scripts/guarda_docs.py` confere.

**Armadilhas que valem hoje:**
- **Asset do Release precisa se chamar sempre `VixyaCortes-Windows.zip`.** Subir como `VixyaCortes-Windows-1.0.1.zip` quebrou o link fixo `/releases/latest/download/VixyaCortes-Windows.zip` (404) na v1.0.1; corrigido renomeando o asset. O `scripts/conferir_release.sh` reprova asset com nome errado.
- **Release recém-criado pode dar 404 ou tamanho antigo por ~1 min** (asset ainda subindo/substituído pelo workflow); esperar e repetir `scripts/conferir_release.sh` antes de entregar o link.
- **O yt-dlp precisa de runtime JS** para o YouTube: o pacote leva `deno.exe` (o yt-dlp acha o Deno pelo PATH, que inclui a pasta do executável). Sem Deno/Node aparece aviso de runtime ausente e alguns formatos podem faltar.
- **IP de datacenter da VPS é bloqueado pelo YouTube** (*"Sign in to confirm you're not a bot"*), mesmo com os principais player clients e com/sem Deno; isso é do ambiente, não do programa. Teste de download real só no PC do dono; na VPS, use yt-dlp falso/local (`IMPOSSIVEL.md`).
- **O `.exe` Windows não roda na VPS** (não há Wine): confira o PE (`file`) e teste a build Linux da mesma fonte; o teste final é no Windows.
- **`--print-to-file after_move:filepath <manifest>`**: a ordem dos argumentos é template e depois arquivo; um yt-dlp falso de teste precisa respeitar isso.
- **Teste com PATH reduzido:** se o PATH tiver só a pasta de teste, script em shell com `mkdir`/`cp`/`cat`/`sleep` falha (não acham os binários); use caminhos absolutos (`/bin/...`) em scripts de teste. Para cancelamento no mock, `exec /bin/sleep` (sem `exec`, o filho segura o pipe e o timeout estoura).
- **`.syso` acompanha a versão:** ao subir `appVersion`, rode `scripts/gerar_syso.sh` (ou o workflow, que regenera) para o `.exe` mostrar a versão certa nas propriedades; o `.syso` fica commitado e é ignorado na build Linux.
- **Capítulos só existem no `--write-info-json`:** o arquivo `.info.json` é apagado depois de ler; não usá-lo como fonte de vídeo no histórico. `history.json` guarda os capítulos junto do item de download/local.

**Lógica central:**
- **Baixar:** valida o link (só `youtube.com`, `m.youtube.com`, `music.youtube.com`, `youtu.be`), exige confirmação, roda um trabalho por vez, salva em `downloads/`, mede a duração com `ffprobe` e guarda `currentInput`.
- **Cortar:** valida cada trecho (`início >= 0`, `fim > início`, `fim <= duração + 0,15 s`), formato (mp4/mp3), altura (0/1080/720/480), pasta absoluta (ou padrão `cortes/`) e espaço livre (≥100 MB); gera nome pedido (saneado; `_1`, `_2`... na fila) ou `..._corte_<início>-<fim>` e evita sobrescrever (` (2)`); após cada corte faz `ffprobe` para o resumo (`output_*`).
- **Vídeo local:** `/api/pick-video` abre o seletor nativo, valida extensão e duração, entra no histórico como `kind: local` (path absoluto) e permite cortar sem download.
- **Miniaturas/capítulos:** `/api/thumbs` limpa `thumbs/` e gera 12 JPEGs (`fps=12/duração`, largura 160) com FFmpeg local; `/api/thumb?i=N` serve em ordem; capítulos vêm do `info.json` do yt-dlp.
- **Cancelar:** `/api/cancel` chama o `context.CancelFunc` do job atual; limpa `.part`/`.ytdl`/`.info.json` do download e remove o MP4/MP3 em andamento do corte; estado vai para "Cancelado pelo usuário.". Cortes já concluídos da fila ficam no histórico.
- **Histórico/atalhos:** todo download, vídeo local e corte entra no topo de `history.json` (máx. 50, sem duplicar); `/api/select` resolve por nome no histórico ou em `downloads/` e restaura capítulos; `/api/open-folder` abre a pasta do último corte (ou `cortes/`); `/api/update-ytdlp` só roda ocioso e substitui `yt-dlp` pelo release oficial; `/api/log` devolve as últimas 64 KB de `vixya_cortes.log`.
- **Estado:** um único job por vez (`busy`); o estado (incluindo `eta`, `speed`, `version`, `chapters`, `cuts_dir`, `output_size/duration/width/height` e `history`) é exposto por `/api/state` e a página atualiza por polling de 800 ms.

## 3. Verificação local
Antes de qualquer coisa pesada na VPS: [`PROTOCOLO_VPS.md`](PROTOCOLO_VPS.md) (memória livre, um comando por vez, apagar `/tmp/opencode/*` no fim).
```bash
python3 scripts/guarda_docs.py            # tem de imprimir "ok"
node --check ...                          # JS extraído de web/index.html (sem erro de sintaxe)
gofmt -l main.go                          # vazio
go vet ./...                              # sem saída
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o /tmp/VixyaCortes.exe .
```
- O Go não fica instalado fixo na VPS; quando precisar, baixar a toolchain em `/tmp/opencode`, compilar os dois alvos (Linux para teste e Windows para conferir o PE) e apagar depois.
- O teste funcional completo (download simulado, corte exato, validações) está na skill `testar-vixya-cortes`. O download real do YouTube pela VPS é bloqueado; ver `IMPOSSIVEL.md`.
- `file /tmp/VixyaCortes.exe` tem de mostrar `PE32+ executable ... x86-64, for MS Windows`.

## 4. Versão e release
1. **Versão:** `appVersion` em `main.go` (`X.Y.Z`), topo de [`ATUALIZACOES.md`](ATUALIZACOES.md) (`## vX.Y.Z (data)`) e §7 deste arquivo; o `scripts/guarda_docs.py` confere os três.
2. **Docs da versão:** uma linha visível em `ATUALIZACOES.md` e entrada no [`APRENDIZADOS.md`](APRENDIZADOS.md) (Causa, Feito, Validação); atualizar o §7.
3. **Release:** tag `vX.Y.Z` em `viniciostristao1/vixya_cortes` com **um único asset `VixyaCortes-Windows.zip`** (o `.zip` contém `VixyaCortes.exe`, `VixyaCortes-minimizado.bat`, `yt-dlp.exe`, `deno.exe`, `ffmpeg.exe`, `ffprobe.exe`, `LEIA-ME.txt`). O workflow `.github/workflows/build-windows.yml` roda em tag `v*` (e manual), instala `go-winres` + `scripts/gerar_syso.sh` (ícone/versão do `.exe`), baixa yt-dlp/Deno/FFmpeg, compila o `.exe`, empacota o `.bat` e publica/substitui o asset; ele rodou e passou nas tags da v1.0.0 à v1.2.0 (2026-12-16/17). Criar o release/tag e deixar o workflow fazer o asset (caminho principal); o build manual da skill `publicar-vixya-cortes` é fallback se o workflow falhar (rode `scripts/gerar_syso.sh` para o ícone/versão).
4. **Publicar** pela skill `publicar-vixya-cortes`, só com o "pode executar" do dono (a cada vez); docs/skills/scripts vão direto com commit e push, sem versão nem release.
5. **Conferência e entrega:** `scripts/conferir_release.sh vX.Y.Z` tem de imprimir "ok"; terminar com o link fixo
   `https://github.com/viniciostristao1/vixya_cortes/releases/latest/download/VixyaCortes-Windows.zip`
   (HTTP 200, tamanho e nome do arquivo).
6. **Commit:** `git add` com os caminhos do diff (o repositório é público; `git add -A` leva o que não devia).

## 5. Pronto (Definition of Done)
- [ ] Mexeu em código: verificação do §3 e teste funcional da skill `testar-vixya-cortes`; `go vet` e JS sem erro.
- [ ] `python3 scripts/guarda_docs.py` imprime "ok".
- [ ] Versão em `main.go`, `ATUALIZACOES.md` e §7 iguais; entrada nova no `APRENDIZADOS.md` (Causa, Feito, Validação).
- [ ] Publicou? Asset exatamente `VixyaCortes-Windows.zip`, `scripts/conferir_release.sh` "ok", link fixo HTTP 200 em `/releases/latest/download/...` e tamanho informado; se subiu `appVersion`, o `.syso` foi regenerado (workflow ou `scripts/gerar_syso.sh`).
- [ ] Armadilha nova que custou caro: lição curta no §2 no mesmo commit da correção.
- [ ] §7 atualizado com data, versão, release, conferências e pendências; sem segredo no diff; nada fora de `/root/vixya_cortes` alterado.
- [ ] Temporários de teste em `/tmp/opencode` apagados e nenhum processo de teste rodando.

## 6. Canal externo
Não se aplica. O projeto é local; a conversa com o dono é pela sessão.

## 7. Estado atual (atualizar a cada versão; item do §5)
**Atualizado em 2026-12-17 · versão `1.2.1`** (`appVersion` em `main.go`; selo e rodapé vêm de `/api/state`).
- **Repositório público:** `viniciostristao1/vixya_cortes` (`main`).
- **Publicado:** release `v1.2.1` (Latest, 2026-12-17), asset único `VixyaCortes-Windows.zip` com 150.309.049 bytes (~143 MiB, workflow `Build Windows` run `49946663101` verde); o link fixo `https://github.com/viniciostristao1/vixya_cortes/releases/latest/download/VixyaCortes-Windows.zip` respondeu HTTP 200 e foi conferido por `scripts/conferir_release.sh` em 2026-12-17. Conteúdo do `.zip`: `VixyaCortes.exe` (ícone/versão 1.2.1.0), `VixyaCortes-minimizado.bat`, `yt-dlp.exe`, `deno.exe`, `ffmpeg.exe`, `ffprobe.exe`, `LEIA-ME.txt`.
- **Novidades da v1.2.0:** fila de cortes (`items`), miniaturas na timeline (`/api/thumbs`), capítulos do YouTube, nome/pasta de saída (seletor nativo), MP4/MP3 e resoluções (original/1080/720/480, sem upscale), vídeo local (`/api/pick-video`), histórico até 50 com busca e `kind: local`, prévia do resultado (`?inline=1`), atalhos (Espaço/I/O/setas), log (`/api/log`), idioma PT/EN, aviso de pouco espaço em disco, ícone/versão do `.exe` (`rsrc_windows_amd64.syso` + `scripts/gerar_syso.sh`) e `VixyaCortes-minimizado.bat`.
- **Histórico das versões:** `v1.0.0` (primeira, sem Deno); `v1.0.1` (Deno + cookies; selo dizia 1.0.0); `v1.0.2` (versão/selo dinâmico); `v1.1.0` (timeline, prévia, histórico, cancelar, tema/ARIA, atualizar yt-dlp); `v1.2.0` (fila, miniaturas, capítulos, formatos, vídeo local, log, PT/EN, ícone/minimizado); `v1.2.1` (correções da auditoria: miniaturas em vídeos longos, troca segura do yt-dlp, rótulos MP3, idioma, arrasto da timeline). O workflow passou nas tags anteriores.
- **Conferências de 2026-12-17 (v1.2.1):** `go vet` ok; build Linux/Windows ok (`PE32+ x86-64`; recursos de ícone/versão extraídos pelo `go-winres`); `node --check` e IDs do JS ok; teste focado com yt-dlp falso + vídeo de 2 s 960×540: capítulos, 12 miniaturas, corte MP3, resumo zerado ao iniciar novo download e cancelamento; `/api/update-ytdlp` trocou o binário (yt-dlp 2026.12.12) sem deixar `.old`; `scripts/guarda_docs.py` ok. Os testes completos da v1.2.0 (fila, 480p, seletores, log) seguem registrados no diário. O `.exe` Windows não foi executado na VPS (sem Wine).
- **Limite conhecido:** baixar do YouTube de dentro da VPS falha com bloqueio de IP (*Sign in to confirm you're not a bot*); `IMPOSSIVEL.md`. O pacote leva `deno.exe` (runtime JS) e cookies opcionais do navegador (Chrome/Edge/Firefox).
- **Pendências:** o dono testar a v1.2.1 no Windows (interface/atalhos/idioma, seletores nativos, fila, miniaturas/capítulos, ícone do `.exe` e `.bat` minimizado); se o YouTube pedir login, usar os cookies do navegador.
- **Decisões em aberto:** nenhuma.

## 8. Referência
**O que é:** aplicativo local para Windows que baixa **um** vídeo do YouTube (ou abre um vídeo do PC) e corta trechos com precisão de 0,1 s — um corte ou uma fila de trechos, em MP4 ou MP3, com resolução opcional. Não edita, não grava legenda, não usa a VPS nem o app de celular do Vixya.

**Princípios:**
1. O pesado (download e corte) roda no PC do dono; a VPS é só código/Release.
2. Um corte por vez, com campos explícitos de minutos, segundos e décimos (formato `mm:ss.d`).
3. Precisão em 0,1 s: reencodagem local com FFmpeg, não cópia por keyframe.
4. Repositório público: sem segredo; ferramentas de terceiros vêm dos releases oficiais (yt-dlp, Deno, FFmpeg do build gyan.dev).
5. Uso responsável: confirmação de direito de uso antes de baixar; links aceitos só do YouTube.

**Técnico:**
- Página única embutida em `web/index.html` (HTML/CSS/JS sem dependências), servida em `127.0.0.1` por um executável Go.
- O executável localiza `yt-dlp.exe`, `deno.exe`, `ffmpeg.exe` e `ffprobe.exe` na própria pasta e os coloca no PATH; em Linux (teste) aceita os mesmos nomes sem `.exe`.
- `main.go` cuida de: validação do link, download com progresso/ETA/velocidade, `ffprobe` da duração, corte com progresso, cancelamento, histórico, abrir pasta, atualizar yt-dlp, estado/API e abertura do navegador.
- Pasta de trabalho no PC: `%USERPROFILE%\Videos\VixyaCortes\{downloads,cortes}` mais `history.json` e `ultimo_download.txt`.
- O `LEIA-ME.txt` acompanha o `.zip`; o `README.md` do repositório tem o mesmo conteúdo para leitura no GitHub.

**Estrutura (conferida em 2026-12-17):**
```
/root/vixya_cortes/
  AGENTS.md  CLAUDE.md  README.md  PROTOCOLO_VPS.md  APRENDIZADOS.md  ATUALIZACOES.md  IMPOSSIVEL.md  LEIA-ME.txt
  main.go  go.mod  build_windows.sh  VixyaCortes-minimizado.bat
  disk_unix.go  disk_windows.go  dialogs_other.go  dialogs_windows.go  minimize_other.go  minimize_windows.go
  rsrc_windows_amd64.syso  assets/{icon.ico,icon.png}
  web/index.html
  .github/workflows/build-windows.yml
  .claude/skills/{testar-vixya-cortes,publicar-vixya-cortes}/SKILL.md
  scripts/{guarda_docs.py,conferir_release.sh,gerar_syso.sh}
```

**Ambiente:** VPS Linux (1 vCPU, ~3,8 GB, compartilhada com o trading) só para editar, compilar e publicar; o uso real é Windows x64. Go 1.23 no build; Python 3 só nos scripts de guarda. O dono é leigo em infra e lê pelo celular: respostas curtas e links diretos.
