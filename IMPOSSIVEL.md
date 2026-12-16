# IMPOSSIVEL.md — o que se tentou e não deu (Vixya Cortes)

Consultar antes de propor ou começar algo novo (`AGENTS.md` §0). Cada caso diz o que se tentou, onde travou e por quê, e de que tipo é:
- **limite do modelo:** tentar de novo quando sair um modelo novo;
- **limite real ou decisão do dono:** não propor de novo.

## Baixar do YouTube de dentro da VPS (2026-12-16) — limite real do ambiente
- **Tentativa:** rodar a build Linux do programa na VPS com o yt-dlp 2026.12.12 para baixar um vídeo curto e público da NASA (`https://www.youtube.com/watch?v=8jwc6WvZLA8`, 31 s).
- **Onde travou:** o YouTube respondeu *"Sign in to confirm you're not a bot"* em todos os player clients testados (`tv`, `android`, `ios`, `web_safari`), com e sem Deno/Node. É bloqueio de IP de datacenter, não erro do programa.
- **Saída:** o pacote leva `deno.exe` e o campo opcional de cookies do navegador (Chrome/Edge/Firefox) para o PC do dono; o teste de download real deve ser feito no Windows (IP residencial). Na VPS, testar o fluxo com yt-dlp falso + vídeo local (`testar-vixya-cortes`).
- **Não propor de novo:** tentar baixar do YouTube pela VPS (com ou sem cookies/contas); isso não valida o uso real e ainda expõe uma conta/IP da VPS.

## Executar o `.exe` Windows na VPS (2026-12-16) — limite real do ambiente
- **Tentativa:** rodar o `VixyaCortes.exe` para testar a interface/rotas na VPS.
- **Onde travou:** não há Wine instalado (e instalar seria pesado e fora do escopo).
- **Saída:** conferir o binário (`file` → `PE32+ ... x86-64`) e testar a build Linux da mesma fonte; o teste final da interface é no Windows do dono.
