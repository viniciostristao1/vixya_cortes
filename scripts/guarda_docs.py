#!/usr/bin/env python3
"""Guarda dos docs do Vixya Cortes: confere o que a Bíblia dos projetos pede.

Só lê. Roda na raiz do repositório (ou recebe a raiz como argumento) e termina com
"ok" (saída 0) ou com a lista do que falhou (saída 1).

Confere:
 1. AGENTS.md com as seções §0 a §8 ("## 0." ... "## 8.").
 2. CLAUDE.md com até 15 linhas (ele entra em toda conversa).
 3. Versão no AGENTS §7 == appVersion em main.go == topo do ATUALIZACOES.md.
 4. Links [texto](caminho) e caminhos `scripts/...`, `.claude/...`, `docs/...` citados
    nos docs vivos e nas skills existem.
 5. Cada skill: name igual à pasta; description com "Não usar" e até 600 caracteres;
    link na tabela do §0 do AGENTS; nome citado no CLAUDE.md; sem cifrão seguido de número.
 6. "AGENTS §N" e "PROTOCOLO_VPS §N" apontam para seção que existe; dentro do AGENTS,
    todo "§N" vai de 0 a 8.
 7. Nenhum "git add -A" usado como comando.
 8. APRENDIZADOS.md e ATUALIZACOES.md com até 15 entradas.
 9. Nada com cara de segredo nos docs e nas skills.

Uso: python3 scripts/guarda_docs.py [raiz]
"""
import os
import re
import sys

RAIZ = os.path.abspath(sys.argv[1] if len(sys.argv) > 1
                       else os.path.join(os.path.dirname(os.path.abspath(__file__)), '..'))
erros = []


def ler(rel):
    with open(os.path.join(RAIZ, rel), encoding='utf-8') as f:
        return f.read()


def existe(rel):
    return os.path.exists(os.path.join(RAIZ, rel))


def erro(msg):
    erros.append(msg)


VIVOS = ['AGENTS.md', 'CLAUDE.md', 'README.md', 'PROTOCOLO_VPS.md', 'IMPOSSIVEL.md']
HISTORIA = ['APRENDIZADOS.md', 'ATUALIZACOES.md']
PASTA_SKILLS = '.claude/skills'
if os.path.isdir(os.path.join(RAIZ, PASTA_SKILLS)):
    skills = sorted(d for d in os.listdir(os.path.join(RAIZ, PASTA_SKILLS))
                    if os.path.isfile(os.path.join(RAIZ, PASTA_SKILLS, d, 'SKILL.md')))
else:
    skills = []
    erro(f'{PASTA_SKILLS}: pasta não existe')
SKILL_MDS = [f'{PASTA_SKILLS}/{s}/SKILL.md' for s in skills]
for rel in VIVOS + HISTORIA:
    if not existe(rel):
        erro(f'{rel}: arquivo não existe (é citado pelo AGENTS §0)')
VIVOS = [r for r in VIVOS if existe(r)]
HISTORIA = [r for r in HISTORIA if existe(r)]

agents = ler('AGENTS.md') if existe('AGENTS.md') else ''


def secoes_de(texto):
    return {int(m.group(1)): m.start() for m in re.finditer(r'^##\s+(\d+)\.', texto, re.M)}


# 1. Seções §0 a §8
secoes = secoes_de(agents)
for n in range(9):
    if n not in secoes:
        erro(f'AGENTS.md: falta a seção "## {n}."')


def secao(n):
    if n not in secoes:
        return ''
    ini = secoes[n]
    depois = [p for p in secoes.values() if p > ini]
    return agents[ini:min(depois) if depois else len(agents)]


# 2. CLAUDE.md curto
if existe('CLAUDE.md'):
    linhas_claude = ler('CLAUDE.md').rstrip('\n').count('\n') + 1
    if linhas_claude > 15:
        erro(f'CLAUDE.md: {linhas_claude} linhas (máximo 15; as regras vivem no AGENTS)')

# 3. Versão do §7 = appVersion = topo do ATUALIZACOES
m7 = re.search(r'versão `(\d+\.\d+\.\d+)`', secao(7))
mm = re.search(r'const\s+appVersion\s*=\s*"([^"]+)"', ler('main.go') if existe('main.go') else '')
ma = re.search(r'^##\s+v(\d+\.\d+\.\d+)\b', ler('ATUALIZACOES.md'), re.M) if existe('ATUALIZACOES.md') else None
if not (m7 and mm and ma):
    erro('versão: não achei "versão `X.Y.Z`" no §7, o appVersion do main.go ou o topo do ATUALIZACOES.md')
else:
    if m7.group(1) != mm.group(1):
        erro(f'AGENTS §7 diz {m7.group(1)}, mas main.go appVersion diz {mm.group(1)}')
    if ma.group(1) != mm.group(1):
        erro(f'ATUALIZACOES.md topo diz v{ma.group(1)}, mas main.go appVersion diz {mm.group(1)}')


# 4. Links e caminhos
def conferir_links(rel, caminhos_tambem):
    t = ler(rel)
    base = os.path.dirname(rel)
    for alvo in re.findall(r'\]\(([^)\s#]+)(?:#[^)]*)?\)', t):
        if alvo.startswith(('http://', 'https://', 'mailto:')):
            continue
        if not existe(os.path.normpath(os.path.join(base, alvo))):
            erro(f'{rel}: link quebrado ({alvo})')
    if not caminhos_tambem:
        return
    for cam in re.findall(r'`((?:scripts|\.claude|docs)/[\w./-]+)`', t):
        if any(c in cam for c in '*<>{}') or 'xxx' in cam.lower():
            continue
        if not existe(cam.rstrip('/')):
            erro(f'{rel}: caminho inexistente ({cam})')


for rel in VIVOS + SKILL_MDS:
    conferir_links(rel, True)
for rel in HISTORIA:
    conferir_links(rel, False)

# 5. Skills
claude = ler('CLAUDE.md') if existe('CLAUDE.md') else ''
tabela = secao(0)
for s, rel in zip(skills, SKILL_MDS):
    t = ler(rel)
    partes = t.split('---')
    if not t.startswith('---') or len(partes) < 3:
        erro(f'{rel}: sem frontmatter (--- name/description ---)')
        continue
    fm = partes[1]
    nome = re.search(r'^name:\s*(.+)$', fm, re.M)
    desc = re.search(r'^description:\s*(.+)$', fm, re.M)
    if not nome or nome.group(1).strip() != s:
        erro(f'{rel}: name tem de ser igual à pasta ({s})')
    if not desc:
        erro(f'{rel}: sem description')
    else:
        d = desc.group(1).strip()
        if 'Não usar' not in d:
            erro(f'{rel}: a description não diz quando não usar ("Não usar ...")')
        if len(d) > 600:
            erro(f'{rel}: description com {len(d)} caracteres (máximo 600; entra em toda conversa)')
    if f'{PASTA_SKILLS}/{s}/SKILL.md' not in tabela:
        erro(f'{rel}: a skill não está na tabela do AGENTS §0')
    if not re.search(r'(?<![\w-])' + re.escape(s) + r'(?![\w-])', claude):
        erro(f'{rel}: a skill não está citada no CLAUDE.md')
    if re.search(r'\$[0-9]', t):
        erro(f'{rel}: cifrão seguido de número (vira argumento da skill; use $NF, cut etc.)')

# 6. Citações de seção
secoes_docs = {'AGENTS': set(secoes)}
if existe('PROTOCOLO_VPS.md'):
    secoes_docs['PROTOCOLO_VPS'] = set(secoes_de(ler('PROTOCOLO_VPS.md')))
for rel in VIVOS + SKILL_MDS:
    if not existe(rel):
        continue
    t = ler(rel)
    for nome, n in re.findall(r'\b(AGENTS|PROTOCOLO_VPS)(?:\.md)?`?\s*§\s*(\d+)', t):
        if nome in secoes_docs and int(n) not in secoes_docs[nome]:
            erro(f'{rel}: cita {nome} §{n}, que não existe')
OUTRO_DOC = re.compile(r'(PROTOCOLO_VPS|README|Bíblia)(\.md)?`?\s*$')
for m in re.finditer(r'(?<![\w`])§\s*(\d+)', agents):
    if OUTRO_DOC.search(agents[max(0, m.start() - 30):m.start()]):
        continue
    if not 0 <= int(m.group(1)) <= 8:
        erro(f'AGENTS.md: cita §{m.group(1)} (o AGENTS vai de §0 a §8)')

# 7. Nada de adicionar tudo de uma vez como comando (citar a proibição no texto pode)
for rel in VIVOS + SKILL_MDS:
    for linha in ler(rel).splitlines():
        s = linha.strip()
        if re.search(r'git add -A\s*(&&|;)', s) or re.match(r'(\$\s*)?git add -A\b', s):
            erro(f'{rel}: "git add -A" como comando (use os caminhos; AGENTS §4)')

# 8. Diário e atualizações curtos
for rel in ('APRENDIZADOS.md', 'ATUALIZACOES.md'):
    if existe(rel):
        n = len(re.findall(r'^## ', ler(rel), re.M))
        if n > 15:
            erro(f'{rel}: {n} entradas (máximo 15). Mover as mais velhas para docs/')

# 9. Cara de segredo
SEGREDO = re.compile(r'ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9_-]{20,}'
                     r'|AKIA[0-9A-Z]{16}|-----BEGIN [A-Z ]*PRIVATE KEY-----|oc_sk_[A-Za-z0-9]{8,}')
for rel in VIVOS + SKILL_MDS + HISTORIA:
    if existe(rel) and SEGREDO.search(ler(rel)):
        erro(f'{rel}: parece conter segredo')

if erros:
    print('\n'.join(erros))
    sys.exit(1)
print('ok')
