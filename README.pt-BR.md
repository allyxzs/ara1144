<p align="center"><img src="assets/demo.gif" alt="ARA 1144 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1144 logo" width="120"></p>

# ARA 1144 — Plano de Audição

**Baixe o volume de escuta, semana a semana — uma escada rosa/violeta que só desce, com pausas silenciosas.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1144/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1144 monta um plano gradual de hábitos de audição a partir de um perfil que você fornece (`goal`, `weeks` 2–12, `minutes_per_day` 5–120, `start_volume_pct` 30–100, `target_volume_pct` menor que o inicial e códigos em `focus`). Semana a semana, interpola um teto de volume do inicial até o alvo — nunca sobe —, divide os minutos diários em blocos de escuta com pausa silenciosa de 5 minutos a cada 15/20/25 minutos conforme a duração, rotaciona tarefas de foco (`quiet_breaks`, `lower_volume_step`, `caption_practice`, `conversation_practice`, `noise_check`, `diary_review`), marca revisão de marco a cada 4 semanas e resume sessões totais, minutos totais e queda semanal média, com nota de segurança por código de foco.

- Escada de volume decrescente (rosa → violeta) como herói, em dashboard escuro premium de vidro
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1144](assets/print.png)

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1144 demo
./bin/ara1144 plan exemplo/plano.json   # alias: plano
./bin/ara1144 grafico assets/grafico.svg
./bin/ara1144 serve   # http://127.0.0.1:11440
./bin/ara1144 demo --lang pt   # en | pt | es
make check
```

## Demo determinística

```text
ARA 1144 — Hearing Plan (demo, 2026-12-17)
goal: Listen comfortably at a lower volume
- week  1  cap  80%  block 15 min · quiet pause 5 min every 15 min  [lower_volume_step, quiet_breaks, caption_practice]
- week  4  cap  67%  block 15 min · quiet pause 5 min every 15 min  [diary_review, lower_volume_step, quiet_breaks]  ★ MILESTONE: review the diary and confirm the cap feels comfortable before stepping down
- week  8  cap  50%  block 15 min · quiet pause 5 min every 15 min  [diary_review, lower_volume_step, quiet_breaks]  ★ MILESTONE: review the diary and confirm the cap feels comfortable before stepping down
56 sessions · 2520 total minutes · avg weekly drop 4.29%
Habit organizer only — not medical advice, diagnosis or treatment, and no substitute for an ENT doctor, speech therapist or audiologist. Sudden hearing loss: seek professional care urgently, the same day. Persistent ringing (tinnitus): see a professional. Never raise volume or noise exposure to compensate.
```

## Exemplo de entrada

Veja [`exemplo/plano.json`](exemplo/plano.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1144","porta":11440}` |
| GET | `/api/demo` | plano da demo determinística |
| POST | `/api/plan` | monta um plano a partir do JSON do perfil |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É apenas um organizador de hábitos graduais — **não é aconselhamento médico, diagnóstico nem tratamento**, e não substitui otorrino, fonoaudiólogo ou audiologista. **Perda auditiva súbita: procure atendimento profissional com urgência, no mesmo dia. Zumbido persistente: procure um profissional.** Os tetos de volume são passos de hábito ilustrativos escolhidos por você, não metas clínicas. Nunca aumente o volume nem a exposição a ruído para compensar.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
