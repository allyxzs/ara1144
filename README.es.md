<p align="center"><img src="assets/demo.gif" alt="ARA 1144 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1144 logo" width="120"></p>

# ARA 1144 — Plan Auditivo

**Baja el volumen de escucha, semana a semana — una escalera rosa/violeta que solo desciende, con pausas silenciosas.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1144/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1144 crea un plan gradual de hábitos auditivos a partir de un perfil que aportas (`goal`, `weeks` 2–12, `minutes_per_day` 5–120, `start_volume_pct` 30–100, `target_volume_pct` menor que el inicial y códigos en `focus`). Semana a semana interpola un techo de volumen desde el inicial hasta el objetivo — nunca sube —, divide los minutos diarios en bloques de escucha con pausa silenciosa de 5 minutos cada 15/20/25 minutos según la duración, rota tareas de enfoque (`quiet_breaks`, `lower_volume_step`, `caption_practice`, `conversation_practice`, `noise_check`, `diary_review`), marca una revisión de hito cada 4 semanas y resume sesiones totales, minutos totales y bajada semanal media, con una nota de seguridad por código de enfoque.

- Escalera de volumen descendente (rosa → violeta) como héroe, en un panel oscuro premium de cristal
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1144](assets/print.png)

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1144 demo
./bin/ara1144 plan exemplo/plano.json   # alias: plano
./bin/ara1144 grafico assets/grafico.svg
./bin/ara1144 serve   # http://127.0.0.1:11440
./bin/ara1144 demo --lang es   # en | pt | es
make check
```

## Demo determinista

```text
ARA 1144 — Hearing Plan (demo, 2026-12-17)
goal: Listen comfortably at a lower volume
- week  1  cap  80%  block 15 min · quiet pause 5 min every 15 min  [lower_volume_step, quiet_breaks, caption_practice]
- week  4  cap  67%  block 15 min · quiet pause 5 min every 15 min  [diary_review, lower_volume_step, quiet_breaks]  ★ MILESTONE: review the diary and confirm the cap feels comfortable before stepping down
- week  8  cap  50%  block 15 min · quiet pause 5 min every 15 min  [diary_review, lower_volume_step, quiet_breaks]  ★ MILESTONE: review the diary and confirm the cap feels comfortable before stepping down
56 sessions · 2520 total minutes · avg weekly drop 4.29%
Habit organizer only — not medical advice, diagnosis or treatment, and no substitute for an ENT doctor, speech therapist or audiologist. Sudden hearing loss: seek professional care urgently, the same day. Persistent ringing (tinnitus): see a professional. Never raise volume or noise exposure to compensate.
```

## Ejemplo de entrada

Mira [`exemplo/plano.json`](exemplo/plano.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1144","porta":11440}` |
| GET | `/api/demo` | plan de la demo determinista |
| POST | `/api/plan` | crea un plan desde el JSON del perfil |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es solo un organizador de hábitos graduales — **no es consejo médico, diagnóstico ni tratamiento**, y no sustituye a un otorrino, logopeda o audiólogo. **Pérdida auditiva súbita: busca atención profesional con urgencia, el mismo día. Zumbido persistente: consulta a un profesional.** Los techos de volumen son pasos de hábito ilustrativos que eliges tú, no objetivos clínicos. Nunca subas el volumen ni la exposición al ruido para compensar.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
