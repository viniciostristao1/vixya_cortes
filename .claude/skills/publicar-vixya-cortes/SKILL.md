---
name: publicar-vixya-cortes
description: Publica uma versão nova do Vixya Cortes (Windows) com conferências, versão em main.go/ATUALIZACOES/§7, push, tag/release, workflow Build Windows (ícone/versão via syso, .bat minimizado, yt-dlp/Deno/FFmpeg) que anexa o VixyaCortes-Windows.zip, conferência do link e entrega. Usar quando o dono der "pode executar" ou pedir para publicar uma versão nova. Não usar para mudança só de documentação, skills ou scripts (commit e push, sem versão nem release) nem para republicar tag sem ordem.
---

# Publicar — Vixya Cortes

Fonte da verdade: `AGENTS.md` §4 e §5, `PROTOCOLO_VPS.md`, `scripts/conferir_release.sh`. Esta skill amarra a ordem e as armadilhas; se divergir do AGENTS, vale o AGENTS e conserte a skill.

## 0. Portão
- Mudança só de documentação, skills, scripts ou `LEIA-ME.txt`? → `python3 scripts/guarda_docs.py`, `git add` com os caminhos, commit e push. Sem versão, sem build, sem release.
- Mudança em `main.go`, `web/index.html` ou no pacote? Só publicar com **"pode executar"** (ou pedido explícito: "publica", "manda o link"). A autorização vale para aquela publicação; a próxima pede de novo. Sem isso: commit local e pare.
- Nunca publicar sem o teste funcional da skill `testar-vixya-cortes` (ou mudança só de docs).

## 1. Versão e docs (antes do push)
1. Subir a versão em `main.go` (`const appVersion = "X.Y.Z"`), no topo do `ATUALIZACOES.md` (`## vX.Y.Z (data)`) e no §7 do `AGENTS.md`; os três têm de bater (`scripts/guarda_docs.py` confere). O selo da página vem de `/api/state`, então acompanha o `appVersion`.
2. Entrada nova no `APRENDIZADOS.md` (topo; Causa, Feito, Validação) e atualizar o §7 com data, versão, release e pendências.
3. Se mudou o pacote (ferramentas novas, `LEIA-ME.txt`), refletir no `README.md` e no `LEIA-ME.txt`.
4. `python3 scripts/guarda_docs.py` → "ok".

## 2. Verificar antes do push
1. `free -h` (pelo menos ~1,5 GB livres); um comando pesado por vez; nada de sub-agentes; tudo em `/tmp/opencode` e apagar no fim (`PROTOCOLO_VPS.md`).
2. Rodar a skill `testar-vixya-cortes` (estático, `go vet`, build Linux, fluxo com yt-dlp falso, `node --check`).
3. Se mexeu no workflow (`.github/workflows/build-windows.yml`), revisar YAML e lembrar que ele instala `go-winres`, roda `scripts/gerar_syso.sh` (ícone/versão a partir do `appVersion`), baixa yt-dlp, Deno e FFmpeg, compila o `.exe`, empacota o `VixyaCortes-minimizado.bat` e substitui o asset com o nome fixo.
   - `rsrc_windows_amd64.syso` fica versionado; se mudou o `appVersion`, rode `scripts/gerar_syso.sh` localmente também (com `go-winres` no PATH) para o fallback manual sair com a versão certa.

## 3. Commit, push, tag e workflow (caminho principal, testado em 2026-12-16)
1. `git add` com os caminhos do diff (não usar `-A`; repo público) e commit (ex.: `release: vX.Y.Z — resumo`); `git push origin main`.
2. Criar o release/tag **sem** asset local: `gh release create vX.Y.Z --repo viniciostristao1/vixya_cortes --title "Vixya Cortes vX.Y.Z (Windows)" --notes "..."`. Empurrar a tag dispara `.github/workflows/build-windows.yml` (evento `push` em tags `v*`), que baixa yt-dlp/Deno/FFmpeg, compila e anexa/substitui `VixyaCortes-Windows.zip`.
3. Achar o run e esperar: `gh run list --repo viniciostristao1/vixya_cortes -L3` → `gh run watch <id> --repo viniciostristao1/vixya_cortes --exit-status`. CI vermelha: não entregar o link.
4. Conferência obrigatória: `scripts/conferir_release.sh vX.Y.Z` tem de imprimir "ok" (asset único com o nome fixo, HTTP 200, content-length igual ao asset e link `latest`). Logo após o run terminar, o link pode servir 404 ou o tamanho antigo por alguns segundos enquanto o CDN troca o arquivo; o script tenta por ~1 min — se ainda falhar, repetir e **não** entregar o link antes de bater.

### Fallback: build manual (se o workflow falhar ou não estiver disponível)
1. Toolchain Go 1.23 em `/tmp/opencode/vc/go`; `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o /tmp/opencode/vc/VixyaCortes.exe .`.
2. Montar `/tmp/opencode/vc/pkg` com `VixyaCortes.exe`, `VixyaCortes-minimizado.bat`, `LEIA-ME.txt`, `yt-dlp.exe`, `deno.exe` (Windows), `ffmpeg.exe`, `ffprobe.exe` (fontes oficiais; pode extrair os 4 últimos da release anterior); zipar com Python e conferir `testzip`.
3. `gh release upload vX.Y.Z /tmp/opencode/vc/VixyaCortes-Windows.zip --repo viniciostristao1/vixya_cortes --clobber` e rodar `scripts/conferir_release.sh vX.Y.Z`. O nome do asset é sempre `VixyaCortes-Windows.zip`; nome versionado dá 404 no link fixo.

## 4. Limpeza e entrega
- Apagar `/tmp/opencode/vc` e conferir que não sobrou processo de teste; `free -h`.
- Atualizar o §7 (release publicado, tamanho, data, link conferido) e o `APRENDIZADOS.md`; commit só de docs e push se mudou depois do release.
- Entregar ao dono: link direto do `.zip` (o arquivo):
  `https://github.com/viniciostristao1/vixya_cortes/releases/latest/download/VixyaCortes-Windows.zip`
  + versão, tamanho do arquivo e nome do arquivo. Se o link não estiver 200, dizer claramente e não chamar de publicado.

## Nunca
- Publicar sem o "pode executar"; usar asset com nome versionado; entregar link sem `scripts/conferir_release.sh` ok.
- Tocar em `/root/trading*`, `/root/vixya`, `/root/vixya_app` ou `/opt/vixya`; rodar build pesado em paralelo com o trading; deixar temporários em `/tmp/opencode`.
- Mencionar segredo, token ou chave em arquivo, commit ou resposta (o repositório é público).
