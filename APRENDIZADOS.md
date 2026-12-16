# APRENDIZADOS.md — técnico / gotchas (Vixya Cortes)

Notas técnicas e decisões. Topo = mais recente. O agente lê só as ~5 do topo; a regra curta de um erro que custou caro vai para o `AGENTS.md` §2 ("Armadilhas que valem hoje").

## 2026-12-16 — v1.1.0 (design: timeline, prévia, histórico, cancelar e acessibilidade)
- **Causa:** pedido do dono depois da revisão de design: aplicar todos os itens de impacto alto, médio e visual/acessibilidade na página do Vixya Cortes.
- **Feito:**
  - endpoint novo `/api/cancel` (context cancel no processo; remove parcial de download e o MP4 em corte), `/api/select` (reaproveita vídeo do histórico validando só o nome dentro de `downloads/`), `/api/open-folder` (Explorer no Windows; `xdg-open`/`open` nos testes), `/api/update-ytdlp` (baixa o release oficial e substitui o binário, só ocioso), `/api/output?name=` (cortes antigos), campos `eta`/`speed`/`history` no estado e histórico persistido em `history.json` (12 itens);
  - `progress-template` do yt-dlp agora traz percentual, ETA e velocidade; corte calcula ETA/velocidade a partir do `out_time_ms`;
  - página: timeline com marcadores arrastáveis e por teclado (setas/Shift/Home/End), seleção e duração, clique para buscar, playhead, prévia do trecho, validação ao digitar, histórico ("Cortar outro trecho"/"Baixar"), "Abrir pasta"/"Copiar caminho", "Colar", cookies em `<details>`, `shorts` no hint, tema claro/escuro, logo SVG, foco visível, ARIA/progressbar e textos maiores.
- **Validação:** `go vet` ok; build Linux/Windows ok (`PE32+ x86-64`); `node --check` ok; conferência de IDs do JS (nenhum faltando); teste funcional na VPS com yt-dlp falso e vídeo de 2 s: version 1.1.0, validações de link/confirmação/duração, download com cookies+ETA, corte 0,5→1,2 s = 0,700000 s, histórico em disco e recarregado no reinício, `/api/select`, `/api/output?name=`, `/api/open-folder` (mock), `/api/cancel` (mock lento com `exec /bin/sleep`) e `/api/update-ytdlp` (baixou yt-dlp 2026.12.12, 40 MB, executou `--version`). O teste do contador de UI (arrastar/teclado/tema) fica para o Windows do dono.
- **Release:** `v1.1.0` publicado pelo workflow `Build Windows` (run `49936640965` verde); asset `VixyaCortes-Windows.zip` com 150.257.480 bytes (~143 MiB); `scripts/conferir_release.sh v1.1.0` → "ok" e link fixo HTTP 200.
- **Pendência:** dono testar a interface no Windows (timeline, prévia, histórico, tema, cancelar e Atualizar yt-dlp).

## 2026-12-16 — v1.0.2 (selo da tela e appVersion mostravam 1.0.0)
- **Causa:** ao preparar a v1.0.1, o `appVersion` do `main.go` e o selo estático `v1.0.0` do `web/index.html` não foram subidos; o guarda de docs (`scripts/guarda_docs.py`) acusou a divergência entre §7/ATUALIZACOES (1.0.1) e `main.go` (1.0.0).
- **Feito:** `appVersion = "1.0.2"`; `State.Version` exposto em `/api/state` e o selo da página passa a ser preenchido pelo servidor (acaba o número fixo no HTML); `ATUALIZACOES.md`, §7 e diário atualizados; release `v1.0.2` publicado; o workflow `Build Windows` rodou na tag e substituiu o asset `VixyaCortes-Windows.zip` (150.025.821 bytes, ~143 MiB).
- **Validação:** `scripts/guarda_docs.py` → "ok"; build Linux/Windows; `scripts/conferir_release.sh v1.0.2` → "ok" (depois da propagação; o link serviu 404/tamanho antigo por alguns segundos); link fixo HTTP 200. O selo agora vem do servidor e acompanha `appVersion`.
- **Armadilha do workflow:** `gh release create` de uma tag nova empurra a tag e dispara o workflow, que reconstrói e substitui o asset alguns segundos depois; o `gh run watch` termina antes de o CDN trocar o arquivo. Sempre repetir `conferir_release.sh` até bater o tamanho do asset antes de entregar.

## 2026-12-16 — padronização pela Bíblia dos projetos (sem versão nova)
- **Causa:** o projeto nasceu no mesmo dia e só tinha código/README; faltavam entrada única, regras, diário, protocolo da VPS, skills e guarda de docs.
- **Feito:** `AGENTS.md` (§0–§8), `CLAUDE.md`, `README.md` apontando para o AGENTS, `PROTOCOLO_VPS.md`, `APRENDIZADOS.md`, `ATUALIZACOES.md`, `IMPOSSIVEL.md`, skills `testar-vixya-cortes` e `publicar-vixya-cortes`, `scripts/guarda_docs.py` e `scripts/conferir_release.sh`. Memória do projeto criada em `/root/.claude/projects/-root/memory/project_vixya_cortes.md` e linha no `MEMORY.md`.
- **Validação:** `python3 scripts/guarda_docs.py` → "ok"; `scripts/conferir_release.sh v1.0.1` → "ok" (link fixo HTTP 200). Mudança só de docs/skills/scripts: commit e push, sem versão nem release.

## 2026-12-16 — v1.0.1 (Deno no pacote, cookies opcionais e correção do asset)
- **Causa (dois achados no teste real na VPS):**
  1. o yt-dlp 2026.12.12 avisou *"No supported JavaScript runtime could be found"*; sem runtime JS alguns formatos do YouTube podem faltar (o pacote v1.0.0 não levava Deno/Node);
  2. o download real pela VPS falhou com *"Sign in to confirm you're not a bot"* em todos os player clients testados (`tv`, `android`, `ios`, `web_safari`) e com/sem Deno — bloqueio de IP de datacenter, não bug do programa;
  3. o release v1.0.1 subiu com o asset chamado `VixyaCortes-Windows-1.0.1.zip`, então o link fixo `/releases/latest/download/VixyaCortes-Windows.zip` deu 404; mesmo depois de renomear, o GitHub levou cerca de 1 min para o link responder 200.
- **Feito:**
  - `deno.exe` incluído no `.zip` (o yt-dlp encontra o Deno pelo PATH, que inclui a pasta do executável);
  - campo opcional **"Se o YouTube pedir login: usar cookies do navegador"** (Chrome/Edge/Firefox → `--cookies-from-browser`);
  - README, LEIA-ME e workflow atualizados para incluir o Deno;
  - asset do release renomeado para o nome fixo; release `v1.0.1` (Latest) com `VixyaCortes-Windows.zip` (150.025.993 bytes, ~143 MiB).
- **Validação:** build Linux + Windows ok (`PE32+ x86-64`); `go vet` ok; fluxo com yt-dlp falso e vídeo de 2 s: corte 0,5→1,2 s = **0,700000 s** (H.264 + AAC); erros de link/confirmação/fim além da duração recusados; `/api/output` HTTP 200; JS sem erro no `node --check`; `testzip` sem erro; link fixo HTTP 200. O `.exe` Windows não foi executado na VPS (sem Wine); o workflow de tag rodou e passou (45 s) e substituiu o asset.
- **Pendência:** o dono testar no Windows; se o YouTube pedir login, usar cookies do navegador.

## 2026-12-16 — v1.0.0 (primeira versão Windows, separada do Vixya de celular)
- **Causa:** o dono queria baixar um vídeo do YouTube no PC e cortar trechos exatos em minutos, segundos e décimos, sem editar e sem pesar a VPS; o Vixya de celular/backend não foi tocado (pedido explícito).
- **Feito:** projeto separado `/root/vixya_cortes` (Go 1.23 + página HTML embutida, servidor local em `127.0.0.1`); baixa via `yt-dlp.exe` e corta via `ffmpeg.exe` com reencode local (precisão de 0,1 s); pasta de trabalho `Videos\VixyaCortes`; pacote `.zip` com `VixyaCortes.exe`, `yt-dlp.exe`, `ffmpeg.exe`, `ffprobe.exe` e `LEIA-ME.txt`; repo público `viniciostristao1/vixya_cortes` e release `v1.0.0`.
- **Validação:** fluxo completo com vídeo de teste (2 s): download simulado + corte 0,5→1,2 s = 0,700000 s; validações de link, confirmação e duração; `go vet` e `node --check` ok; pacote com `testzip` ok. Memória do teste na VPS apagada no fim.
- **Ficou para depois:** runtime JS (resolvido na v1.0.1), cookies opcionais (resolvido na v1.0.1), teste do dono no Windows.
