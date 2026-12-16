# Vixya Cortes (Windows)

Aplicativo local para **baixar um vídeo do YouTube no seu PC e cortar um trecho exato** (minutos, segundos e décimos). É separado do app de celular e do backend do Vixya: tudo roda no seu computador, e a VPS não é usada para baixar nem cortar.

**Comece por [`AGENTS.md`](AGENTS.md)** (regras, estado atual em §7 e referência). Documentos: [`PROTOCOLO_VPS.md`](PROTOCOLO_VPS.md) (como trabalhar na VPS), [`APRENDIZADOS.md`](APRENDIZADOS.md) (diário técnico), [`ATUALIZACOES.md`](ATUALIZACOES.md) (o que mudou para o usuário) e [`IMPOSSIVEL.md`](IMPOSSIVEL.md) (o que não deu e por quê).

## Baixar

1. Baixe o pacote: [**VixyaCortes-Windows.zip**](https://github.com/viniciostristao1/vixya_cortes/releases/latest/download/VixyaCortes-Windows.zip)
2. Extraia a pasta (clique direito → Extrair tudo) em qualquer lugar, ex.: `C:\VixyaCortes`.
3. Abra **`VixyaCortes.exe`**. O navegador abre sozinho em `http://127.0.0.1:...`.

O `.zip` já leva junto `yt-dlp.exe`, `deno.exe` (runtime JS que o yt-dlp usa no YouTube), `ffmpeg.exe`, `ffprobe.exe` e `LEIA-ME.txt` — não precisa instalar nada.

## Como usar

1. Cole o link do vídeo do YouTube (vídeo único; não aceita playlist).
2. Marque a confirmação de que você tem direito de usar o conteúdo e clique em **Baixar vídeo**. Se o YouTube pedir login ("confirme que você não é um robô"), escolha seu navegador no campo opcional de cookies (Chrome/Edge/Firefox).
3. Com o vídeo carregado, escolha **Início** e **Fim** em minutos, segundos (0–59) e décimos (0–9) — ou arraste os marcadores da linha do tempo / use o teclado. Dá para usar "Usar posição do vídeo" e **Ver/ouvir trecho** para conferir o intervalo antes de cortar.
4. Clique em **Cortar e salvar MP4**. O corte é feito com reencodagem local (precisão de 0,1 s) e salvo em:
   - `C:\Users\<seu-usuario>\Videos\VixyaCortes\cortes\...mp4`
   - e também dá para baixar pelo próprio navegador, abrir a pasta ou copiar o caminho.
5. O progresso mostra porcentagem, tempo restante e velocidade; **Cancelar tarefa** interrompe download ou corte. A seção **Recentes** guarda os últimos downloads e cortes: "Cortar outro trecho" reaproveita o vídeo baixado e cortes antigos podem ser baixados de novo.
6. O botão no canto alterna **tema claro/escuro**; o rodapé tem **Atualizar yt-dlp** para quando o YouTube mudar.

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

O pacote de release junta o executável com `yt-dlp.exe` e `deno.exe` (releases oficiais) e `ffmpeg.exe`/`ffprobe.exe` (build essentials do gyan.dev).
Licenças: yt-dlp (Unlicense), Deno (MIT), FFmpeg (GPL; binário do build gyan.dev).
