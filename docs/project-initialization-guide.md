# 项目初始化指引

## 项目功能与用户价值
- **场景覆盖全面**：覆盖日常记账、预算规划、资产追踪与月度复盘等关键场景，帮助个人与家庭获得完整的资金流闭环。
- **隐私自主可控**：自托管部署，账本数据完全掌握在自己手中，可自由选择 SQLite、MySQL 或 PostgreSQL，并可运行在 NAS、家用服务器或云主机。
- **跨终端一致体验**：桌面与移动端自适配界面，结合 PWA 能力可离线添加交易或在桌面上获得类原生体验。
- **全球化友好**：支持多语言、多货币、自动汇率与时区感知，适合跨境消费、差旅或多币种资产管理。
- **智能化效率工具**：结合地图定位、票据图片上传与 AI/MCP 能力，实现凭证识别、智能分类与异常提醒，降低手工录入成本。

### 核心模块拆解
- **账本与账户体系**：两级账户与分类树，配合多币种资产视图与余额快照，帮助用户从资产视角理解资金流向。
- **流水录入与自动化**：支持单笔/批量新增、重复交易、模板化录入，附加票据、地理位置等信息，全面保留交易上下文。
- **报表分析与可视化**：内置趋势图、预算执行、分类对比等报表，并提供高级筛选、搜索与自定义聚合，协助识别消费模式与超支风险。
- **数据导入导出与迁移**：兼容 CSV、OFX、QFX、QIF、IIF、Camt.053、MT940、GnuCash、Firefly III、Beancount 等格式，便于迁移历史数据与执行定期备份。
- **智能助手与扩展能力**：票据 OCR、AI 分类建议与 MCP 集成用于提升录入效率，同时预留 Webhook、外部数据同步等扩展空间。
- **系统管理与安全控制**：提供用户与角色管理、2FA、登录限流、PIN/WebAuthn 锁屏等安全措施，满足多人协作与数据保护需求。

## 环境准备
- 安装 **Node.js 18+** 与 npm，执行 `npm install` 安装前端依赖。
- 安装 **Go 1.21+** 并配置 GOPATH/代理（可使用 `go env -w GOPROXY=https://proxy.golang.org,direct`）。
- （可选）准备数据库（SQLite/MySQL/PostgreSQL）；若使用云存储、SMTP、AI 等服务，提前获取密钥。
- 如需容器化，可安装 Docker 及 docker-compose；详细见下文“Docker & 容器化”。

## 配置文件准备
- 拷贝示例配置：
  ```bash
  cp conf/ezbookkeeping.example.ini conf/ezbookkeeping.ini
  ```
- 调整 `conf/ezbookkeeping.ini`：
  - **[server]**：`domain`、`root_url`、`listen_port` 需与实际部署一致。
  - **[database]**：配置 `driver` 与连接字符串。默认 SQLite，可改用 MySQL/PostgreSQL。
  - **[storage]**：若使用对象存储（S3、Qiniu 等）请设置对应键值。
  - **[smtp]**、**[ai]**、**[map]** 等章节根据需求开启。
- 本地敏感覆盖：新建 `conf/ezbookkeeping.local.ini`，运行时追加 `--config conf/ezbookkeeping.local.ini`。

## 数据库准备
- 默认自动迁移，首次运行后端即可创建表结构。
- 使用 MySQL/PostgreSQL 时：
  1. 手动创建数据库（如 `CREATE DATABASE ezbookkeeping CHARACTER SET utf8mb4;`）。
  2. 在配置文件中写入 `dsn`（注意权限）。
- 测试环境建议使用独立库或 SQLite 文件防止污染生产数据。
- 若需要手动迁移，可运行 `go run . server migrate --config ...` 查看迁移日志。

## 后端启动
- 默认启动（读取 `conf/ezbookkeeping.ini`）：
  ```bash
  go run . server run
  ```
- 指定配置文件或端口：
  ```bash
  go run . server run --config conf/ezbookkeeping.local.ini --port 9090
  ```
- 日志输出到 `log/` 目录，可在配置中设置 `log_level`、`log_format`。
- 常见 CLI：
  - `go run . server migrate`：执行数据库迁移。
  - `go run . user create --username ...`：创建初始管理员。

## 前端启动与打包
- 开发热更新：
  ```bash
  npm run serve
  ```
  Vite 默认监听 `:8081`，并向后台 `:8080` 代理接口。
- 生产构建：
  ```bash
  npm run build
  ```
  产物生成于 `dist/`，可部署到静态文件服务器（Nginx、S3）。
- 静态资源在 `public/`，多语言在 `src/locales/`，全局样式位于 `src/styles/`。

## Docker & 容器化
- 构建 Docker 镜像：
  ```bash
  ./build.sh docker
  ```
  或手动 `docker build -t ezbookkeeping .`。
- 使用 docker-compose（示例）：
  ```yaml
  version: "3"
  services:
    ezbookkeeping:
      image: ezbookkeeping:latest
      ports:
        - "8080:8080"
      volumes:
        - ./conf/ezbookkeeping.ini:/app/conf/ezbookkeeping.ini:ro
        - ./data:/app/data
        - ./log:/app/log
  ```
- 生产部署建议：
  - 设置 `DOMAIN`、`ROOT_URL` 环境变量或在配置文件中写死。
  - 将 `data/`、`log/`、`storage/` 等挂载到持久卷。
  - 如需前后端分离部署，可先运行 `npm run build` 将 `dist/` 与后端容器一起提供。

## 目录结构速览
- **cmd/**：命令行入口（`webserver.go` 为主服务）。
- **pkg/**：后端核心（API、Service、Model、Utils 等）。
- **src/**：前端 Vue 3 + TS 代码（组件、视图、Pinia store、样式）。
- **public/**：前端静态资源。
- **conf/**：配置文件模板与实际配置。
- **templates/**：邮件、AI 模板。
- **docker/**、`.github/`、`.gitea/`：容器与 CI 配置。
- **build.sh / build.ps1**：打包与发布脚本。

## 质量保证
- 后端单测：
  ```bash
  go test ./...
  ```
- 前端测试：
  ```bash
  npm test
  ```
- 类型检查 + Lint：
  ```bash
  npm run lint
  ```
- 若需 CI 本地预检，可执行 `npm run lint && go test ./...`。

## 常见问题 FAQ
- **前端无法请求后端**：确认 Vite 代理配置或 `conf/ezbookkeeping.ini` 中的 `domain/root_url` 设置正确。
- **数据库连接失败**：检查 `dsn`、网络、防火墙及字符集；可通过 `go run . server migrate --config ...` 观察错误信息。
- **静态文件不显示**：生产部署时确认 `dist/` 已挂载或复制到正确位置，后端模板模式下需开启 `enable_frontend_embed`。
- **批量删除交易调试**：参考 `docs/batch-transaction-deletion.md` 了解批量 API 与前端多选流程。

## 提交与协作建议
- Commit 信息保持简洁、有行动动词（如 “Add batch transaction delete API”）。
- 提交前确保 `npm run lint`、`npm test`、`go test ./...` 通过。
- PR 描述中附带改动说明、相关 issue 以及 UI 改动截图/GIF。
- 配置项更新应同步修改 `conf/ezbookkeeping.example.ini` 并在文档中说明。
