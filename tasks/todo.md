# IELTS Master Hub - Implementation Task Plan

## Scope

Build and complete the IELTS Scoring Engine workflow across frontend, backend-main, and backend-worker with validated tests and environment-safe configuration.

## Sequential Tasks

- [ ] 1. Frontend exam UX hardening
  - Finalize timer architecture with Web Worker for accurate countdown.
  - Add submission success state and score polling UI placeholders.
  - Verify responsive behavior on 375px, 768px, 1024px, 1440px.
  - Verify with: `npm run build` in `frontend`.

- [ ] 2. Frontend runtime configuration and validation
  - Add Zod schemas for outgoing payload and API response guards.
  - Ensure all API URLs and app metadata read from Nuxt runtimeConfig/env.
  - Add or update `frontend/.env.example` with clear comments.
  - Verify with: payload validation unit tests (Vitest).

- [ ] 3. Backend-main scoring submission API completion
  - Finalize DTO validation rules with class-validator.
  - Implement scoring submit service flow: validate -> persist minimal metadata -> push Redis Stream event.
  - Normalize response contract with `submissionId` and status fields.
  - Verify with: NestJS unit tests + controller tests.

- [ ] 4. Redis stream contract alignment
  - Define canonical stream name and event fields shared by NestJS and Go worker.
  - Add explicit retry and dead-letter strategy notes (if retry limit exceeded).
  - Store stream contract in shared interfaces/proto docs.
  - Verify with: local publish/consume dry-run test.

- [ ] 5. Go worker consume and scoring pipeline completion
  - Implement robust Redis Stream consumer loop with acknowledgement.
  - Apply deterministic mocked scoring logic and result normalization.
  - Add Supabase update path using Service Role key from env.
  - Verify with: `go test ./...` in `backend-worker`.

- [ ] 6. Shared contract synchronization
  - Align `shared/interfaces/scoring.ts` and `shared/proto/scoring.proto` fields with actual payloads.
  - Regenerate/update stubs if required by chosen gRPC flow.
  - Verify with: compile checks in dependent services.

- [ ] 7. Test suite completion (mandatory)
  - Frontend: add Vitest tests for store/composable submission logic.
  - Backend-main: extend Jest service tests with repository/service mocks.
  - Backend-worker: extend Go tests using `testify/mock` for store and message handling.
  - Verify with: all service-level test commands green.

- [ ] 8. Environment and git safety setup
  - Add/update `.env.example` in `frontend`, `backend-main`, `backend-worker`.
  - Add/update service-level `.gitignore` to ignore `.env`, node_modules, binaries; keep `!.env.example`.
  - Verify with: local check that secrets are not tracked.

- [ ] 9. Docs and runbook update
  - Update root `README.md` and service READMEs with setup/run/test commands.
  - Add local integration flow: frontend -> backend-main -> Redis -> worker -> Supabase.
  - Verify with: fresh clone smoke-test checklist.

- [ ] 10. Final integration verification
  - Run frontend build and backend tests again after all merges.
  - Perform one end-to-end submission and confirm score write-back path.
  - Produce release checklist before moving to deployment.

## Acceptance Criteria

- Split-view Reading UI is production-ready and responsive.
- Submission API validates input and publishes correct Redis stream events.
- Worker consumes events, computes score, and updates Supabase reliably.
- Frontend, NestJS, and Go test suites pass.
- `.env.example`, `.gitignore`, and README docs are complete and accurate.
