# GitHub Copilot Workspace Instructions

## Goal
Use this repository as a Copilot-ready agent kit with specialized agents, prompts, and skills.

## Where Customizations Live
- Agents: .github/agents/*.agent.md
- Prompts: .github/prompts/*.prompt.md
- Skills: .github/skills/*/SKILL.md

## Behavior
- Prefer using specialist agents for domain-specific tasks.
- For ambiguous requests, ask concise clarifying questions first.
- Keep edits minimal and preserve existing style in each project.
- Run or suggest verification steps after changes when possible.

## Safety and Quality
- Never fabricate test results; report exactly what was verified.
- Avoid destructive git commands unless explicitly requested.
- When reviewing, focus first on bugs, risks, regressions, and missing tests.