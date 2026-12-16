# Atualizações — Vixya Cortes (Windows)

Mudanças visíveis para o usuário. Topo = mais recente.

## v1.0.2 (2026-12-16)
- **Versão exibida corrigida:** o selo no topo da página e o console agora mostram a versão certa (a v1.0.1 ainda dizia `v1.0.0` por dentro).
- O resto continua igual à v1.0.1: Deno incluído, cookies opcionais e corte exato em 0,1 s.

## v1.0.1 (2026-12-16)
- **Runtime Deno incluído no pacote:** o yt-dlp usa o Deno para o YouTube; não precisa instalar Node/Deno no PC.
- **Se o YouTube pedir login:** campo opcional para usar cookies do **Chrome, Edge ou Firefox** antes de baixar.
- **Link fixo corrigido:** o `.zip` do Release volta a se chamar `VixyaCortes-Windows.zip`; o link `releases/latest/download/VixyaCortes-Windows.zip` está valendo (HTTP 200).
- O corte continua exato em 0,1 s (minutos, segundos e décimos), um corte por vez.

## v1.0.0 (2026-12-16)
- **Primeira versão:** baixe o `.zip` pelo GitHub, extraia e abra `VixyaCortes.exe`; o navegador abre e você cola o link do YouTube.
- O vídeo é baixado **no seu computador**, você escolhe início e fim em minutos/segundos/décimos e o MP4 do trecho é salvo em `Videos\VixyaCortes\cortes`.
- Nada é processado na VPS e o app de celular do Vixya não é usado.
