# CLAUDE.md — Vixya Cortes (Windows)

Carregado sozinho em toda sessão. As regras vivem no `AGENTS.md`; aqui fica só o que mais se esquece.

1. Ler o `AGENTS.md` inteiro (§0 a §8) antes de agir.
2. Ao abrir a sessão: `git status -sb`, `git log -5` e o §7 do `AGENTS.md`.
3. Skills do projeto (tabela do §0): `testar-vixya-cortes`, `publicar-vixya-cortes`.
4. Do diário (`APRENDIZADOS.md`), só as ~5 entradas do topo. Antes de propor algo novo, o `IMPOSSIVEL.md`.
5. VPS pelo `PROTOCOLO_VPS.md` (um comando pesado por vez; apagar `/tmp/opencode` no fim). Nada de `/root/vixya`, `/root/vixya_app` nem `/root/trading`.
6. Publicar/release só com o "pode executar" do dono (§4); docs, skills e scripts vão direto no commit e push.
7. Ao fechar: §7 em dia, `python3 scripts/guarda_docs.py` dando "ok" e commit por caminho.
