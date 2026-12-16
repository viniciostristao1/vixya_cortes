---
name: publicar-vixya-cortes
description: Publica uma versão nova do Vixya Cortes (Windows) com conferências, versão em main.go/ATUALIZACOES/§7, build do .exe, zip com yt-dlp/Deno/FFmpeg, push, Release com o asset de nome fixo VixyaCortes-Windows.zip, conferência do link e entrega. Usar quando o dono der "pode executar" ou pedir para publicar uma versão nova. Não usar para mudança só de documentação, skills ou scripts (commit e push, sem versão nem release) nem para republicar tag sem ordem.
---

# Publicar — Vixya Cortes

Fonte da verdade: `AGENTS.md` §4 e §5, `PROTOCOLO_VPS.md`, `scripts/conferir_release.sh`. Esta skill amarra a ordem e as armadilhas; se divergir do AGENTS, vale o AGENTS e conserte a skill.

## 0. Portão
- Mudança só de documentação, skills, scripts ou `LEIA-ME.txt`? → `python3 scripts/guarda_docs.py`, `git add` com os caminhos, commit e push. Sem versão, sem build, sem release.
- Mudança em `main.go`, `web/index.html` ou no pacote? Só publicar com **"pode executar"** (ou pedido explícito: "publica", "manda o link"). A autorização vale para aquela publicação; a próxima pede de novo. Sem isso: commit local e pare.
- Nunca publicar sem o teste funcional da skill `testar-vixya-cortes` (ou mudança só de docs).

## 1. Versão e docs (antes do build)
1. Subir a versão em `main.go` (`const appVersion = "X.Y.Z"`), no topo do `ATUALIZACOES.md` (`## vX.Y.Z (data)`) e no §7 do `AGENTS.md`; os três têm de bater (`scripts/guarda_docs.py` confere).
2. Entrada nova no `APRENDIZADOS.md` (topo; Causa, Feito, Validação) e atualizar o §7 com data, versão, release e pendências.
3. Se mudou o pacote (ferramentas novas, `LEIA-ME.txt`), refletir no `README.md` e no `LEIA-ME.txt`.

## 2. Verificar e construir (VPS: `PROTOCOLO_VPS.md`)
1. `free -h` (pelo menos ~1,5 GB livres); um comando pesado por vez; nada de sub-agentes; tudo em `/tmp/opencode/vc`.
2. Rodar a skill `testar-vixya-cortes` (estático, build Linux, fluxo com yt-dlp falso, `go vet`, `node --check`).
3. Build Windows: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o /tmp/opencode/vc/VixyaCortes.exe .` (toolchain Go 1.23 em `/tmp/opencode/vc/go`).
4. Montar o pacote em `/tmp/opencode/vc/pkg`:
   - `VixyaCortes.exe` (recém-gerado);
   - `LEIA-ME.txt` do repositório;
   - `yt-dlp.exe` (release oficial `yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe`);
   - `deno.exe` (extraído de `denoland/deno/releases/latest/download/deno-x86_64-pc-windows-msvc.zip`);
   - `ffmpeg.exe` e `ffprobe.exe` (extraídos de `gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip`).
   - O download do FFmpeg é lento (~2–4 min); se preferir, baixar o `.zip` da release anterior e trocar `VixyaCortes.exe`, `deno.exe` e `LEIA-ME.txt`.
5. Compactar com Python (`zipfile`, deflate) em `/tmp/opencode/vc/VixyaCortes-Windows.zip`; conferir `zipfile.ZipFile(...).testzip()` e listar os 6 arquivos.
6. `scripts/guarda_docs.py` → "ok"; `file VixyaCortes.exe` → `PE32+ ... x86-64 ... MS Windows`.

## 3. Commit, push e Release
1. `git add` com os caminhos do diff (não usar `-A`; repo público) e commit (ex.: `release: vX.Y.Z — resumo`); `git push origin main`.
2. Criar a tag `vX.Y.Z` com o asset **exatamente** `VixyaCortes-Windows.zip`:
   `gh release create vX.Y.Z /tmp/opencode/vc/VixyaCortes-Windows.zip --repo viniciostristao1/vixya_cortes --title "Vixya Cortes vX.Y.Z (Windows)" --notes "..."`.
   **Nunca** subir com o nome versionado (ex.: `VixyaCortes-Windows-X.Y.Z.zip`): o link fixo é `/releases/latest/download/VixyaCortes-Windows.zip` e o nome errado dá 404.
3. Alternativa existente: o workflow `.github/workflows/build-windows.yml` roda em tag `v*` e também baixa/builda/empacota/publica com o nome certo; foi criado em 2026-12-16 e **não foi rodado** — se usar, conferir com o script e atualizar o diário.
4. Conferência obrigatória: `scripts/conferir_release.sh vX.Y.Z` tem de imprimir "ok" (asset único com o nome fixo, HTTP 200, content-length igual ao asset e link `latest` se for a Latest). O GitHub pode levar ~1 min para o link recém-criado responder 200; o script tenta por ~1 min — se ainda falhar, repetir depois e não entregar o link.

## 4. Limpeza e entrega
- Apagar `/tmp/opencode/vc` e conferir que não sobrou processo de teste; `free -h`.
- Atualizar o §7 (release publicado, tamanho, data, link conferido) e o `APRENDIZADOS.md`; commit só de docs se mudou depois do release.
- Entregar ao dono: link direto do `.zip` (o arquivo):
  `https://github.com/viniciostristao1/vixya_cortes/releases/latest/download/VixyaCortes-Windows.zip`
  + versão, tamanho do arquivo e nome do arquivo. Se o link não estiver 200, dizer claramente e não chamar de publicado.

## Nunca
- Publicar sem o "pode executar"; usar asset com nome versionado; entregar link sem `scripts/conferir_release.sh` ok.
- Tocar em `/root/trading*`, `/root/vixya`, `/root/vixya_app` ou `/opt/vixya`; rodar build pesado em paralelo com o trading; deixar temporários em `/tmp/opencode`.
- Mencionar segredo, token ou chave em arquivo, commit ou resposta (o repositório é público).
