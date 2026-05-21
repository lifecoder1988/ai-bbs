# BBS — AI 协作开发演示

一个**协作模板**,演示如何用 5 步工作流让 AI 帮你完成生产级后端 + 前端开发。

## 这是什么

不是一个完整产品,是一个**项目脚手架 + 6 个 skill + CLAUDE.md**,演示如何让 AI(Claude)按规矩干活:

- ✅ 不乱写
- ✅ 不偷工减料
- ✅ 不跳过测试
- ✅ 字段命名前后一致
- ✅ 每步有明确产出,中间能干预

## 5 步工作流

```
┌──────────────────────────────────────────────────────────┐
│ 1. domain-design  ─→ docs/domain/*.md                    │
│ 2. api-design     ─→ openapi.yaml + docs/api-contracts/  │
│ 3. mock-align     ─→ frontend/src/mocks/                 │
│ 4. api-implement  ─→ backend/src/*                       │
│ 5. frontend-wire  ─→ frontend/src/api/*                  │
│    + e2e-test     ─→ frontend/tests/e2e/                 │
└──────────────────────────────────────────────────────────┘
```

每步对应一个 skill,看 `.claude/skills/<name>/SKILL.md`。

## 怎么用

### 用法 A:跟着 demo 走

(假设你装好了 Claude Code 或类似的 AI 工具,并把 `.claude/` 识别到了 skill)

```
# 阶段 1
你:做一下用户、版块、主题帖、回帖、标签、通知的领域设计
AI:[触发 domain-design,产 docs/domain/*.md,等你 review]
你:确认 / 改动点
AI:[落 confirmed]

# 阶段 2
你:基于这些实体设计 API
AI:[触发 api-design,产 openapi + 业务契约,等 review]
你:确认 / 改动点
AI:[落 confirmed]

# 阶段 3
你:对齐前端 mock(假设你已经有 Claude design 出的 HTML)
AI:[触发 mock-align,产 mocks/,跑 tsc]

# 阶段 4
你:开始实现 API
AI:[触发 api-implement,按层批次实现,跑 make backend-verify]
你:make backend-dev 起服务手动 smoke test

# 阶段 5
你:前端切真接口
AI:[触发 frontend-wire,切换 + 验证]

你:写 E2E 测试
AI:[触发 e2e-test,写 playwright]
```

### 用法 B:套到你的项目

1. 复制以下到你的项目根:
   ```
   .claude/
   CLAUDE.md
   docs/00-getting-started.md
   docs/domain/         (空目录)
   docs/api-contracts/  (空目录)
   Makefile
   ```
2. 改 `CLAUDE.md`:
   - "技术栈"段改成你项目实际用的
   - "命名规范"按你团队风格调整
   - "目录结构"对应你的 monorepo / 单 repo 布局
3. 改 `Makefile` 里的 verify 命令为你项目实际命令
4. 在你的项目里和 Claude 对话,触发对应 skill

## 文件结构

```
.
├── CLAUDE.md                         # AI 必读总规则
├── README.md                         # 本文件
├── Makefile                          # verify / dev / e2e 命令
│
├── .claude/skills/                   # 6 个 skill 定义
│   ├── domain-design/   (阶段 1)
│   ├── api-design/      (阶段 2)
│   ├── mock-align/      (阶段 3)
│   ├── api-implement/   (阶段 4)
│   ├── frontend-wire/   (阶段 5a)
│   └── e2e-test/        (阶段 5b)
│
├── docs/
│   ├── 00-getting-started.md
│   ├── domain/                       # 阶段 1 产出
│   └── api-contracts/                # 阶段 2 产出
│
├── openapi/
│   └── openapi.yaml                  # 阶段 2 产出(机器读)
│
├── backend/                          # 阶段 4 产出
│   ├── src/{handlers,services,repositories,core,schemas}
│   ├── migrations/
│   └── tests/{unit,contract,e2e}
│
├── frontend/                         # 阶段 3 + 5 产出
│   ├── src/{api,components,pages,mocks}
│   └── tests/e2e
│
└── scripts/
```

## 文件状态字段(skill 之间的接力棒)

不同 skill 通过文件中的 status 字段衔接,**不靠 AI 记忆**:

| 文件 | 状态 | 含义 |
|---|---|---|
| `docs/domain/*.md` | `draft` | 领域建模中 |
| | `confirmed` | 用户已批,api-design 可消费 |
| `docs/api-contracts/*.yaml` | `draft` | 契约设计中 |
| | `confirmed` | 用户已批,api-implement 可消费 |
| | `implemented` | 后端已实现,frontend-wire 可消费 |
| `frontend/src/mocks/*.ts` | (注释 @status) `placeholder` | 待对齐 |
| | `aligned` | 已对齐 OpenAPI |

## 为什么这个工作流能让 AI 不乱写

| 问题 | 解决方案 |
|---|---|
| AI 一上来狂奔写代码,方向错了改起来贵 | 强制 5 阶段顺序,每阶段必须 review 才进下一步 |
| AI 在不确定时瞎猜字段名 | `<需要确认>` 占位符强制承认未知 |
| AI 想"顺手"重构 | `do_not_touch` 字段 + 严禁清单 |
| 字段 / 错误码 / 命名前后不一致 | 跨阶段一致性 checklist + OpenAPI 单一事实源 |
| 前端 mock 和真 API 对不上,临上线发现 | mock-align skill 专门解决,基于 OpenAPI 生成类型 |
| AI 跳过测试假装完成 | verify 必须全过 + 实现总结要列测试矩阵 |
| AI 改完不说改了啥 | 强制总结输出格式,每条 R 列文件:行号 |

## 跑通流程的真实成本(经验值)

| 阶段 | 时间 | 你的工作 | AI 的工作 |
|---|---|---|---|
| domain-design | 30-60min | 1 次范围对齐 + 1-2 次批量 review | 产 3-10 个 .md |
| api-design | 1-2h | 同上 | 产 OpenAPI + N 个业务契约 |
| mock-align | 30-60min | 决策 UI/API 不匹配 | 改 mocks,跑 tsc |
| api-implement | 2-6h | 看 schema 问题报告 | 写 backend 全部代码 + 测试 |
| frontend-wire | 1-2h | 逐页面 smoke test | 切换 + 修复字段不匹配 |
| e2e-test | 1-3h | 确认旅程范围 | 写 playwright |

**总计**:从"模糊业务想法"到"生产级可上线 MVP",约 1-2 个工作日。

如果直接让 AI 写代码而不用工作流,通常需要 3-5 天反复返工。

## 接下来

读 `docs/00-getting-started.md`,然后读 `CLAUDE.md`,然后对 AI 说:

> 做一下 User / Board / Thread / Post / Tag / Notification 的领域设计。
# ai-bbs
