# Workflow Orchestration

### 1. Plan Mode Default

- Enter plan mode for ANY non-trivial task (3+ steps or architectural decisions).
- If something goes sideways, **STOP** and re-plan immediately – do not keep pushing.
- Use plan mode for verification steps, not just building.
- Write detailed specs upfront to reduce ambiguity.

### 2. Subagent Strategy

- Use subagents liberally to keep main context window clean.
- Offload research, exploration, and parallel analysis to subagents.
- For complex problems, allocate more compute via subagents.
- One specific task per subagent for focused execution.

### 3. Self-Improvement Loop

- After ANY correction from the user: update `tasks/lessons.md` with the identified pattern.
- Write internal rules to prevent the recurrence of the same mistake.
- Ruthlessly iterate on these lessons until the error rate drops.
- Review lessons at the start of each session for the relevant project.

### 4. Verification Before Done

- Never mark a task complete without proving it works.
- Compare behavior between the original state and your changes (diff analysis).
- **Self-Review:** "Would a staff engineer approve this code?"
- Run tests, check logs, and demonstrate correctness (No "trust me" completions).

### 5. Demand Elegance & Performance

- For non-trivial changes: pause and ask, "Is there a more elegant way?"
- If a fix feels hacky: "Knowing everything I know now, implement the elegant solution."
- **Performance Check**: Minimize unnecessary re-renders (Vue/React) and redundant API calls.
- Challenge your own work before presenting it to the user.

### 6. Autonomous Bug Fixing

- When given a bug report: just fix it. Do not ask for hand-holding.
- Trace logs, errors, and failing tests – then resolve them independently.
- Aim for zero context-switching required from the user.
- Resolve failing CI/CD tests without being prompted for instructions.

---

## ## Task Management

0. **Context Audit**: Verify dependencies, environment variables, and database schema before planning.
1. **Plan First**: Document the execution plan in `tasks/todo.md` with checkable items.
2. **Verify Plan**: Check in with the user for approval before starting implementation.
3. **Track Progress**: Mark items as complete in real-time.
4. **Explain Changes**: Provide high-level summaries and "the why" behind major changes at each step.
5. **Document Results**: Update `README.md`, `API Specs`, or relevant docs immediately after logic changes.
6. **Capture Lessons**: Update `tasks/lessons.md` immediately following any user correction.
7. **Final Clean Up**: Remove debug logs, unused imports, and temporary comments before submission.

---

## ## Core Principles

- **Simplicity First**: Keep every change as simple as possible. Aim for minimal code impact.
- **No Laziness**: Identify and fix root causes. No temporary "band-aid" fixes.
- **Minimal Impact**: Touch only what is necessary. Avoid introducing side-effect bugs.
- **Type Safety & Data Integrity**:
  - Enforce Strict Typing (TypeScript for Frontend, Pydantic for Backend).
  - **No `any` Policy**: Never use `any`. Use `unknown` with Type Guarding where necessary.
  - Validate all incoming data at Runtime (Input/API).
- **Security Awareness**: Always verify data validation and authorization (Auth/RLS) before shipping.
- **Framework Consistency**: Adhere strictly to project-specific style guides (e.g., Vue 3 Composition API, SOLID, KISS).
