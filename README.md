# Vixya Cortes (Windows)

Aplicativo local para **baixar um vídeo do YouTube no seu PC e cortar um trecho exato** (minutos, segundos e décimos). Tudo roda no seu computador: a VPS do Vixya não é usada, e o app de celular do Vixya não é tocado.

## Baixar

1. Baixe o pacote: [**VixyaCortes-Windows.zip**](https://github.com/viniciostristao1/vixya_cortes/releases/latest/download/VixyaCortes-Windows.zip)
2. Extraia a pasta (clique direito → Extrair tudo) em qualquer lugar, ex.: `C:\VixyaCortes`.
3. Abra **`VixyaCortes.exe`**. O navegador abre sozinho em `http://127.0.0.1:...`.

O `.zip` já leva junto `yt-dlp.exe`, `deno.exe` (runtime JS que o yt-dlp usa no YouTube), `ffmpeg.exe` e `ffprobe.exe` — não precisa instalar nada.

## Como usar

1. Cole o link do vídeo do YouTube (vídeo único; não aceita playlist).
2. Marque a confirmação de que você tem direito de usar o conteúdo e clique em **Baixar vídeo**. Se o YouTube pedir login ("confirme que você não é um robô"), escolha seu navegador no campo opcional de cookies (Chrome/Edge/Firefox).
3. Com o vídeo carregado, preencha **Início** e **Fim** em minutos, segundos (0–59) e décimos (0–9). Dá para usar os botões "Usar posição do vídeo" com o player.
4. Clique em **Cortar e salvar MP4**. O corte é feito com reencodagem local (precisão de 0,1 s) e salvo em:
   - `C:\Users\<seu-usuario>\Videos\VixyaCortes\cortes\...mp4`
   - e também dá para baixar pelo próprio navegador.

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

## Para quem for recompilar

O código-fonte está neste repositório (`main.go` + `web/index.html`, Go 1.23). O executável Windows é gerado com:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o VixyaCortes.exe .
```

O pacote de release junta o executável com `yt-dlp.exe` e `deno.exe` (releases oficiais) e `ffmpeg.exe`/`ffprobe.exe` (build essentials do gyan.dev).
Licenças: yt-dlp (Unlicense), Deno (MIT), FFmpeg (GPL; binário do build gyan.dev).
