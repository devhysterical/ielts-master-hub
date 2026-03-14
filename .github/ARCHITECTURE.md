# Antigravity Kit Architecture

Copilot-first AI agent customization kit.

---

## Overview

This repository now uses a dual-layer model:

- `.github/` is the runtime layer for GitHub Copilot customization discovery.
- `.agent/` is the source template layer kept for backward compatibility and regeneration workflows.

Current validated inventory in `.github/`:

- 20 specialist agents
- 37 skills
- 11 slash prompts
- 4 master scripts

---

## Directory Structure

```plaintext
.github/
|-- agents/                   # 20 Copilot agents (*.agent.md)
|-- prompts/                  # 11 Copilot slash prompts (*.prompt.md)
|-- skills/                   # 37 skills (SKILL.md + optional scripts/references)
|-- scripts/                  # 4 master runtime/validation scripts
|-- shared/                   # Shared assets (ui-ux-pro-max)
`-- copilot-instructions.md   # Workspace-level Copilot instructions

.agent/                       # Legacy/source templates (not primary runtime)
```

---

## Agents (20)

Specialist AI personas in `.github/agents`:

- backend-specialist
- code-archaeologist
- database-architect
- debugger
- devops-engineer
- documentation-writer
- explorer-agent
- frontend-specialist
- game-developer
- mobile-developer
- orchestrator
- penetration-tester
- performance-optimizer
- product-manager
- product-owner
- project-planner
- qa-automation-engineer
- security-auditor
- seo-specialist
- test-engineer

---

## Skills (37)

Domain skills in `.github/skills`:

- api-patterns
- app-builder
- architecture
- bash-linux
- behavioral-modes
- brainstorming
- clean-code
- code-review-checklist
- database-design
- deployment-procedures
- documentation-templates
- frontend-design
- game-development
- geo-fundamentals
- i18n-localization
- intelligent-routing
- lint-and-validate
- mcp-builder
- mobile-design
- nextjs-react-expert
- nodejs-best-practices
- parallel-agents
- performance-profiling
- plan-writing
- powershell-windows
- python-patterns
- red-team-tactics
- rust-pro
- seo-fundamentals
- server-management
- systematic-debugging
- tailwind-patterns
- tdd-workflow
- testing-patterns
- vulnerability-scanner
- web-design-guidelines
- webapp-testing

---

## Prompts (11)

Copilot slash prompts in `.github/prompts`:

- /brainstorm
- /create
- /debug
- /deploy
- /enhance
- /orchestrate
- /plan
- /preview
- /status
- /test
- /ui-ux-pro-max

All prompts use Copilot-compatible placeholder format `{{input}}`.

---

## Script System

Master scripts in `.github/scripts`:

- `checklist.py` - Core priority checks
- `verify_all.py` - Full verification suite
- `auto_preview.py` - Preview utilities
- `session_manager.py` - Session context management

Skill-level scripts: 16 Python scripts under `.github/skills/**/scripts`.

### Usage

```bash
# Quick validation during development
python .github/scripts/checklist.py .

# Full verification before release
python .github/scripts/verify_all.py . --url http://localhost:3000
```

---

## Copilot Compatibility Rules

- Place agents only in `.github/agents/*.agent.md`.
- Place slash prompts only in `.github/prompts/*.prompt.md`.
- Place skills only in `.github/skills/<skill-name>/SKILL.md`.
- Keep `name` in skill frontmatter aligned with folder name.
- Keep prompt frontmatter valid and avoid duplicate frontmatter blocks.

---

## Statistics

| Metric | Value |
| --- | --- |
| Total Agents | 20 |
| Total Skills | 37 |
| Total Prompts | 11 |
| Total Scripts | 4 (master) + 16 (skill-level) |

---

## Quick Reference

| Need | Agent | Recommended Skills |
| --- | --- | --- |
| Web App | frontend-specialist | frontend-design, nextjs-react-expert, tailwind-patterns |
| API | backend-specialist | api-patterns, nodejs-best-practices, database-design |
| Mobile | mobile-developer | mobile-design |
| Database | database-architect | database-design |
| Security | security-auditor | vulnerability-scanner, red-team-tactics |
| Testing | test-engineer | testing-patterns, webapp-testing, tdd-workflow |
| Debug | debugger | systematic-debugging |
| Planning | project-planner | brainstorming, plan-writing, architecture |