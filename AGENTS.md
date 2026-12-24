# Development instructions

Before implementing any development request in this repository, read the project skills relevant to the work:

- `.agents/skills/carbon-frontend/SKILL.md`
- `.agents/skills/frontend-architecture/SKILL.md`
- `project-skills/go-sqlite-backend/SKILL.md`
- `project-skills/go-backend-architecture/SKILL.md`

For a cross-tier change, define the API contract in `API_SPECIFICATION.md` before implementing either tier. Agents decide API contracts, refactoring and technical design without asking. The only user gate is functionality: if the requested functionality is incomplete or ambiguous, ask the user and stop. Never assume functional answers.

## Team workflow

Feature work and behaviour changes go through the agent factory, [customfactory](https://github.com/redjhawk/customfactory), installed in `.factory/` (see the block below). Its project settings are in `.factory/config.sh`, and the rules this project adds to its stages in `.factory/local/`.

For small changes made interactively outside the factory (CI, documentation, tooling), keep refactoring, dependency updates and formatting in their own commits or PRs, stage files explicitly to preserve unrelated work, and never amend existing commits.

<!-- factory:begin (managed by the agent factory installer; edit outside this block) -->
## Agent factory

Feature work and behaviour changes go through the agent factory (`.factory/core/docs/WORKFLOW.md`): specification, use cases, test cases, technical specification, tests first (TDD), implementation, verification on the running system, independent two-axis review, triage and merge. The supervisor's queue launches the next issue; to launch one by hand, dispatch the factory workflow with its number or run `.factory/core/bin/factory run <issue>`. Prepare issues with the owner using the `/factory-request` skill.

When you run as one of the factory's stage agents, the stage prompt is your task: do that stage only; the pipeline commits, pushes and opens pull requests. This project's own rules above and below this block, and its skills, keep applying to the code you write.
<!-- factory:end -->
