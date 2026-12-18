<p align="center"><img src="assets/demo.gif" alt="ARA 1920 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1920 logo" width="120"></p>

# ARA 1920 — Meat Cuts Atlas

**Cada corte no diagrama, com método, temperatura-alvo e alertas honestos de segurança alimentar.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1920/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1920 é um atlas local de cortes de carne: informe cortes com peso, espessura e ponto desejado e ele devolve a zona do diagrama, o método certo, temperaturas-alvo e de retirada (com calor residual), tempo estimado de cocção e descanso, porções e um alerta claro quando o ponto pedido fica abaixo do mínimo de segurança alimentar daquele animal.

- Diagrama de açougueiro com zonas acesas pela sua seleção
- Catálogo de cortes bovinos, suínos, ovinos e de frango com método por corte
- Escala de ponto do malpassado ao bem-passado com temperatura de retirada
- Mínimo de segurança sinalizado por animal (frango 74 °C, porco 63 °C)
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1920](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1920 demo
./bin/ara1920 atlas exemplo/cortes.json
./bin/ara1920 grafico assets/grafico.svg
./bin/ara1920 serve   # http://127.0.0.1:19200
make check
```

## Demo determinística

```text
ARA 1920 — Meat Cuts Atlas (demo, 2026-12-18)
brisket          beef     zone chuck      low-slow  well         target 90 C pull 90 C · cook 270 min · rest 45 min · 10.0 servings · safe
lamb rack        lamb     zone rib        roast     medium       target 60 C pull 56 C · cook 39 min · rest 10 min · 3.3 servings · WARNING below safety minimum 63 C
ribeye           beef     zone rib        grill     medium-rare  target 54 C pull 52 C · cook 16 min · rest 10 min · 1.8 servings · WARNING below safety minimum 63 C
pork chop        pork     zone loin       pan       medium       target 60 C pull 58 C · cook 10 min · rest 5 min · 1.3 servings · WARNING below safety minimum 63 C
chicken breast   poultry  zone whole bird pan       well         target 74 C pull 72 C · cook 10 min · rest 5 min · 1.1 servings · safe
total 3.16 kg · longest cook 270 min · 3 safety warning(s)
```

## Entrada de exemplo

[`exemplo/cortes.json`](exemplo/cortes.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1920","porta":19200}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/atlas` | análise principal (corpo JSON) |

## Testes

```bash
make check
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:19200`, sem rede externa, sem CDN, sem telemetria. Seus dados nunca saem da sua máquina.

## Limites honestos

Limites honestos: os tempos são estimativas por espessura e método — confira sempre com termômetro de sonda. Ponto abaixo do mínimo de segurança (sobretudo frango e carne moída) tem risco real; o atlas sinaliza, mas não torna seguro. Não substitui a orientação oficial de segurança alimentar.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
