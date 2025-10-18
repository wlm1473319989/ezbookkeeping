# Repository Guidelines

## Project Structure & Module Organization
Backend Go sources live under `pkg/` (API, services, models, utils) with commands in `cmd/` and the entry point `ezbookkeeping.go`. Configuration comes from `conf/ezbookkeeping.ini`; email and AI templates sit in `templates/`, and fixtures in `testdata/`. The Vue 3 + TypeScript frontend occupies `src/`, with static assets in `public/` and build output in `dist/`. CI, packaging scripts, and container assets live in `.github/`, `.gitea/`, `docker/`, and the root build scripts.

## Build, Test, and Development Commands
Run the backend locally with `go run . server run`, which serves on `:8080` using the default INI config. Start the frontend with `npm run serve`; it launches Vite on `:8081` and proxies API calls to the backend. Produce a production bundle with `npm run build`. Execute backend tests via `go test ./...` and frontend tests with `npm test`. Lint and type-check the frontend using `npm run lint`. Package releases with `./build.sh package -o ezbookkeeping.tar.gz` on Unix-like systems or `.\build.ps1 package -Output ezbookkeeping.zip` on Windows.

## Coding Style & Naming Conventions
Respect `.editorconfig`: 4-space indent globally, Go files use tabs, and `package.json` sticks to 2 spaces. Frontend code follows `eslint.config.mjs`; keep imports ordered, eliminate unused symbols, and prefer explicit types. Vue components are PascalCase (e.g., `BalanceChart.vue`), TypeScript models in `src/models/` use snake_case filenames, and Go packages are lowercase with underscores where needed; exported Go identifiers remain CamelCase.

## Testing Guidelines
Place frontend specs under `src/**/__tests__/` with the `.test.ts` suffix and avoid generated files like `*_gen.ts`. Backend tests belong beside their sources as `_test.go` files and should use table-driven cases to cover edge scenarios in validation, services, and utilities. Always run `npm test` and `go test ./...` before submitting changes.

## Commit & Pull Request Guidelines
Write concise, imperative commit messages (e.g., `fix crash on import`) and reference issues via `(#123)` when relevant. Pull requests must describe the change, link related issues, and include screenshots or GIFs for UI updates. Call out breaking changes or database migrations explicitly, and ensure `npm run lint`, `npm test`, and `go test ./...` succeed before requesting review.

## Security & Configuration Tips
Never hard-code secrets or API keys; configure them in `conf/ezbookkeeping.ini` or environment variables such as `NODE_ENV` and `buildUnixTime`. Default ports are `8080` for the backend and `8081` for the Vite dev server. Use `.gitignore` for local overrides, and configure optional AI or map providers via the config file rather than committing keys.

## MCP 工具调用规范
- **总体原则**：调用规范优先级用户级规则大于项目级。单轮对话仅调用一种 MCP 服务，确保调用范围最小化并且结果可追溯；若遇失败需按降级策略给出保守结论并说明局限。
- **Sequential Thinking（规划分解）**：在任务需要多步骤拆解、方案比选或里程碑规划时调用；输入需包含目标与约束，输出限制 6-10 步、每步一句。
- **Serena（代码语义检索/编辑）**：定位符号、分析引用或进行精准插入替换时优先调用；使用 find_symbol、find_referencing_symbols、search_for_pattern 等工具前需先限定作用范围；编辑前调用 `think_about_task_adherence`，编辑后记录修改原因与位置。
- **Context7（官方文档聚合）**：查询框架/SDK/API 官方文档且本地知识不足时调用；先执行 resolve-library-id 确认库 ID，再用 get-library-docs 指定 topic 与 tokens（默认 ≤5000）；引用结果需标注库 ID、版本与段落定位。
- **DuckDuckGo（网页检索）**：获取最新动态、官方公告或网络资料时调用；搜索关键词控制在 12 个以内并添加限定词（如 `site:`、`filetype:`、`after:`），结果 ≤35 条，优先权威站点且需标注抓取时间与来源。
- **调用日志**：每次成功使用 MCP 后在回复末尾追加“工具调用简报”，包含工具名、触发原因、主要参数、结果概览、时间戳及是否重试。
- **失败与退避**：若遭遇 429 或网络异常，退避 20 秒并缩小查询范围；若仍失败需说明未能外呼并提供基于本地信息的替代建议。
