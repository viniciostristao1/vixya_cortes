# PROTOCOLO_VPS.md — como trabalhar no Vixya Cortes sem derrubar a VPS

A VPS tem **3,8 GB de RAM** (1 vCPU) e roda o robô do trading, os apps e as sessões de IA juntos. O Vixya Cortes usa a VPS só para guardar o código e gerar o pacote; o programa em si roda no Windows do dono. Mesmo assim, build de Go, download das ferramentas do Windows (FFmpeg, Deno, yt-dlp) e testes feitos aqui consomem memória, CPU e disco — este protocolo existe para isso não atrapalhar o trading nem derrubar as sessões (vale para o agente OpenCode, Claude ou outro).

## 1. Antes de qualquer coisa pesada

```bash
free -h    # confirmar pelo menos ~1,5 GB disponíveis; se estiver apertado, espere ou pare
ps aux | grep -Ei "go |ffmpeg|yt-dlp|vixyacortes" | grep -v grep
```

- Se a memória estiver abaixo de ~1 GB disponível, **pare e relate**; não inicie build nem teste pesado.
- Nada de sub-agentes: a VPS é pequena e eles somam memória.

## 2. Regras de execução

- **Um comando pesado por vez** (compilar Go, rodar FFmpeg de teste, baixar/compactar 150–240 MB). Não rode dois em paralelo.
- **Sempre em `/tmp/opencode`** (toolchain Go, yt-dlp, Deno, zip do Windows, vídeo de teste) e **apague no fim**. `~/Videos` e o repositório ficam limpos.
- **Build de teste é Linux ou cross-compile**; o `.exe` Windows não roda aqui (não há Wine). O FFmpeg/ffprobe do Vixya (`/root/vixya/bin/`) podem ser usados só como leitura em symlink no teste, sem alterar nada em `/root/vixya`.
- **Download real do YouTube pela VPS é bloqueado** (*Sign in to confirm you're not a bot*): não insista nem tente contornar com cookies/contas na VPS. Teste o fluxo com yt-dlp falso ou vídeo local (`IMPOSSIVEL.md`).
- **Teste com vídeo curto** (1–2 s, 160×90) e `nice -n 19`; não use vídeo longo nem rode vários FFmpeg.
- **Nunca tocar** em `/root/trading*`, `/root/vixya`, `/root/vixya_app`, `/opt/vixya` nem no crontab. Este projeto só mexe em `/root/vixya_cortes` e em `/tmp/opencode`.

## 3. Limpeza obrigatória no fim

```bash
rm -rf /tmp/opencode/vtest /tmp/opencode/vc   # pastas de teste que você criou
ps aux | grep -E "[v]ixyacortes|[y]t-dlp"     # não pode sobrar processo de teste
free -h
```

- `scripts/guarda_docs.py` é leve e roda a qualquer hora.
- Depois de publicar, apague também o zip local e as ferramentas baixadas; o Release no GitHub é a fonte de verdade.

## 4. Se um comando for interrompido ou falhar

- Interrompeu no meio (ex.: `pkill` que matou o próprio shell)? Confira processos, estado dos arquivos e memória antes de repetir; não presuma que terminou.
- Falhou por memória/OOM: **pare e relate**; não tente de novo em loop.
- Apagar `downloads/` do repo não é necessário: eles ficam fora do git (em `Videos` do usuário/`/tmp`).
