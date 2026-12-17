# Vixya Cortes (Windows)

Aplicativo local para **baixar um vídeo do YouTube no seu PC e cortar um trecho exato** (minutos, segundos e décimos). É separado do app de celular e do backend do Vixya: tudo roda no seu computador, e a VPS não é usada para baixar nem cortar.

**Comece por [`AGENTS.md`](AGENTS.md)** (regras, estado atual em §7 e referência). Documentos: [`PROTOCOLO_VPS.md`](PROTOCOLO_VPS.md) (como trabalhar na VPS), [`APRENDIZADOS.md`](APRENDIZADOS.md) (diário técnico), [`ATUALIZACOES.md`](ATUALIZACOES.md) (o que mudou para o usuário) e [`IMPOSSIVEL.md`](IMPOSSIVEL.md) (o que não deu e por quê).

## Baixar

1. Baixe o pacote: [**VixyaCortes-Windows.zip**](https://github.com/viniciostristao1/vixya_cortes/releases/latest/download/VixyaCortes-Windows.zip)
2. Extraia a pasta (clique direito → Extrair tudo) em qualquer lugar, ex.: `C:\VixyaCortes`.
3. Abra **`VixyaCortes.exe`** (ou `VixyaCortes-minimizado.bat` para iniciar com a janela minimizada). O navegador abre sozinho em `http://127.0.0.1:...`.

O `.zip` já leva junto `yt-dlp.exe`, `deno.exe` (runtime JS que o yt-dlp usa no YouTube), `ffmpeg.exe`, `ffprobe.exe`, `VixyaCortes-minimizado.bat` e `LEIA-ME.txt` — não precisa instalar nada.

## Como usar

1. Cole o link do vídeo do YouTube (vídeo único; não aceita playlist).
2. Marque a confirmação de que você tem direito de usar o conteúdo e clique em **Baixar vídeo**. Se o YouTube pedir login ("confirme que você não é um robô"), escolha seu navegador no campo opcional de cookies (Chrome/Edge/Firefox).
3. Com o vídeo carregado, escolha **Início** e **Fim** em minutos, segundos (0–59) e décimos (0–9) — ou arraste os marcadores da linha do tempo / use o teclado. Dá para usar "Usar posição do vídeo" e **Ver/ouvir trecho** para conferir o intervalo antes de cortar.
4. Clique em **Cortar e salvar MP4**. O corte é feito com reencodagem local (precisão de 0,1 s) e salvo em:
   - `C:\Users\<seu-usuario>\Videos\VixyaCortes\cortes\...mp4`
   - e também dá para baixar pelo próprio navegador, abrir a pasta ou copiar o caminho.
5. O progresso mostra porcentagem, tempo restante e velocidade; **Cancelar tarefa** interrompe download ou corte. A seção **Recentes** guarda os últimos downloads e cortes: "Cortar outro trecho" reaproveita o vídeo baixado e cortes antigos podem ser baixados de novo.
6. **Fila e extras:** "Adicionar trecho à fila" junta vários trechos e **Cortar todos** gera todos de uma vez. A linha do tempo mostra **miniaturas** e **capítulos** do YouTube quando existem. Dá para escolher **nome e pasta de saída**, formato **MP4/MP3** e resolução (Original/1080p/720p/480p), abrir um **vídeo do PC** sem baixar, e o resultado toca na própria tela com duração, resolução e tamanho.
7. **Atalhos:** Espaço (play/pause), I (início), O (fim), ←/→ (0,1 s; Shift = 1 s). O botão no canto alterna **tema claro/escuro** e o seletor PT/EN muda o idioma; o rodapé tem **Atualizar yt-dlp** e **Copiar log de diagnóstico**.

Os vídeos baixados ficam em `C:\Users\<seu-usuario>\Videos\VixyaCortes\downloads`.

## O que é feito onde

| Etapa | Onde roda |
|---|---|
| Página da interface | No seu PC (`127.0.0.1`) |
| Download do YouTube | No seu PC (`yt-dlp.exe`) |
| Corte / reencode | No seu PC (`ffmpeg.exe`) |
| VPS / app de celular | **Nada** |

## Observações

- Resolução máxima do download: **1080p**.
- Um download e um corte por vez; a barra mostra o progresso.
- Links aceitos: `youtube.com`, `m.youtube.com`, `music.youtube.com`, `youtu.be`.
- **Direito de uso:** use apenas conteúdo próprio, autorizado pelo dono ou com licença que permita o uso. O YouTube só permite download com autorização.

## Rodar e verificar

- Guarda dos docs (leve, roda a qualquer hora): `python3 scripts/guarda_docs.py` → tem de imprimir "ok".
- Conferir o Release e o link fixo: `scripts/conferir_release.sh vX.Y.Z` → tem de imprimir "ok".
- Build/verificação de código na VPS seguem [`PROTOCOLO_VPS.md`](PROTOCOLO_VPS.md) e o §3 do [`AGENTS.md`](AGENTS.md). O `.exe` Windows é gerado com:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o VixyaCortes.exe .
```

O pacote de release junta o executável com `yt-dlp.exe` e `deno.exe` (releases oficiais), `ffmpeg.exe`/`ffprobe.exe` (build essentials do gyan.dev), `VixyaCortes-minimizado.bat` e `LEIA-ME.txt`. O ícone e a versão do `.exe` vêm de `rsrc_windows_amd64.syso`, gerado por `scripts/gerar_syso.sh` (requer `go-winres`; o workflow faz isso com a versão do `main.go`).
Licenças: yt-dlp (Unlicense), Deno (MIT), FFmpeg (GPL; binário do build gyan.dev).
