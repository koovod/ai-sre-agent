# SRE Agent (AI-powered)

SRE Agent is a lightweight cross-platform CLI tool for Linux and macOS that collects system metrics and sends them to ChatGPT for automated SRE-style diagnostics.

It acts as a local observability agent with an AI-based diagnosis engine.

---

## Features

- Works on Linux and macOS
- Collects system metrics:
  - CPU usage
  - Memory usage
  - Disk usage
- Sends aggregated state to ChatGPT
- Receives:
  - Diagnosis
  - Potential issues
  - Recommendations
- Single static binary (Go)
- No external dependencies (except OpenAI API)

---

## Architecture

System Collectors → Aggregator → Formatter (JSON) → ChatGPT API → Diagnosis


---

## Tech Stack

- Language: Go
- System metrics: gopsutil
- API: OpenAI Chat Completions
- Output format: JSON + natural language

---

## Installation

```
git clone https://github.com/yourname/sre-agent
cd sre-agent
go mod tidy
```
## Configuration
Set your OpenAI API key:
```
export OPENAI_API_KEY=sk-xxxx
```
Run
```
go run .
```
Or build binary:
```
go build -o sre-agent
./sre-agent
```
## Example Output
===== SRE DIAGNOSIS =====

High CPU usage detected (87%).
Main contributor: java process.
Risk of OOM in ~20 minutes.

Recommendations:
- Restart service
- Increase memory limit
- Check garbage collection


## Project Vision

SRE Agent is designed as:

Local AI-powered SRE assistant

Autonomous diagnostic agent

Lightweight alternative to Datadog/NewRelic

Foundation for self-healing infrastructure

## Roadmap

Planned features:

Network metrics

File descriptor usage

Top processes

Risk scoring

Watch mode (daemon)

Prometheus export

Slack / Telegram alerts
