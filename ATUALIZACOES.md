# Atualizações — Vixya Cortes (Windows)

Mudanças visíveis para o usuário. Topo = mais recente.

## v1.2.1 (2026-12-17)
- **Botão e download seguem o formato:** ao escolher MP3, o botão vira "Cortar e salvar MP3" e o resultado oferece "Baixar MP3".
- **Idioma PT/EN mais completo:** ao trocar o idioma, capítulos, informações do vídeo, fila, recentes e rótulos são atualizados.
- **Miniaturas em vídeos longos:** os 12 quadros cobrem o vídeo inteiro (antes podiam ficar só no começo em vídeos com mais de ~20 min).
- **Linha do tempo:** soltar um marcador não move mais o vídeo por engano (clique após arrastar é ignorado).
- **Atualizar yt-dlp mais seguro:** se a troca falhar, o arquivo antigo é restaurado em vez de apagado.
- **Novo download:** o resumo/tamanho do corte anterior some ao iniciar outro download.

## v1.2.0 (2026-12-17)
- **Fila de cortes:** marque vários trechos do mesmo vídeo ("Adicionar trecho à fila") e use **Cortar todos** de uma vez.
- **Miniaturas na linha do tempo:** o FFmpeg local gera quadros do vídeo para você achar o trecho visualmente.
- **Capítulos do YouTube:** quando o vídeo tem capítulos, eles aparecem como marcas na linha e botões clicáveis para pular até o capítulo.
- **Nome e pasta de saída:** campo para o nome do arquivo, pasta editável com **Escolher** (seletor do Windows) e "Abrir pasta" abre a pasta certa.
- **Formatos e resoluções:** MP4 (vídeo) ou **MP3 (só áudio)**; resolução Original, 1080p, 720p ou 480p (sem aumentar um vídeo menor).
- **Vídeo do PC:** botão para abrir um vídeo local sem baixar do YouTube.
- **Recentes maiores:** até 50 itens, com busca por nome; vídeos locais também entram.
- **Prévia do resultado:** o MP4/MP3 do corte toca na própria tela e mostra duração, resolução e tamanho.
- **Atalhos de teclado:** Espaço (play/pause), I (início), O (fim), ←/→ (0,1 s; Shift = 1 s).
- **Log de diagnóstico:** botão "Copiar log de diagnóstico" para enviar em caso de erro.
- **Idioma:** seletor PT/EN no topo.
- **Windows:** ícone e propriedades (versão) no `.exe`; `VixyaCortes-minimizado.bat` inicia com a janela minimizada.
- **Disco:** avisa se faltar espaço livre antes de baixar/cortar.

## v1.1.0 (2026-12-16)
- **Linha do tempo visual:** arraste os marcadores de início e fim (ou use o teclado), veja o trecho destacado e a duração na hora; clique na linha para mover o vídeo.
- **Prévia do trecho:** botão "Ver/ouvir trecho" toca só o intervalo escolhido antes de cortar.
- **Resultado mais útil:** botões "Abrir pasta", "Copiar caminho" e "Baixar MP4".
- **Progresso melhor:** barra com porcentagem, tempo restante estimado e velocidade; botão **Cancelar tarefa** durante download/corte.
- **Recentes:** últimos downloads e cortes; "Cortar outro trecho" reaproveita um vídeo já baixado sem baixar de novo; cortes antigos podem ser baixados outra vez.
- **Validação enquanto digita:** avisa se segundos/décimos estão fora, se o fim é menor que o início ou se passa da duração do vídeo.
- **Mais opções:** botão "Colar" no link, suporte a `youtube.com/shorts` e cookies do navegador recolhidos em "Avançado".
- **Visual e acessibilidade:** logo próprio, tema claro/escuro, foco visível, navegação por teclado, textos maiores nos tempos, rótulos ARIA; rodapé com versão e botão "Atualizar yt-dlp".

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
