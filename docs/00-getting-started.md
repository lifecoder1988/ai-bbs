# BBS — 项目导引

## 这个项目演示什么

一个用 AI(Claude)辅助开发的**生产级**小项目,目标:演示 5 步工作流如何避免 AI 乱写。

不是一个产品。是一个**协作模板**——你可以把它当骨架,套到自己的项目上。

---

## 5 步工作流速览

```
1. domain-design     → docs/domain/*.md          (领域模型)
2. api-design        → openapi/openapi.yaml      (契约)
                     + docs/api-contracts/*.yaml (单接口业务契约)
3. mock-align        → frontend/src/mocks/*.ts   (前端 mock)
4. api-implement     → backend/src/*             (后端实现)
5. frontend-wire     → frontend/src/api/*        (前端切真接口)
   + e2e-test        → frontend/tests/e2e/*      (端到端测试)
```

每步**有专门的 skill**,看 `.claude/skills/<name>/SKILL.md`。

---

## 怎么用这个项目模板

### 用法 A:跟着 demo 走一遍

按 README 里的 6 个步骤,和 Claude 对话一遍,你会得到一个可运行的 BBS。

### 用法 B:套到你的项目

1. 复制 `.claude/`、`CLAUDE.md`、`docs/`、`Makefile` 到你的项目
2. 改 `CLAUDE.md` 里的"技术栈"、"命名规范"、"目录结构"为你的实际情况
3. 开始用对应 skill

---

## 目录速查

```
.
├── CLAUDE.md                          # 项目级总规则,AI 必读
├── Makefile                           # verify 命令集合
├── README.md                          # 本项目演示说明
│
├── .claude/skills/                    # 6 个 skill
│   ├── domain-design/                 # 阶段 1
│   ├── api-design/                    # 阶段 2
│   ├── mock-align/                    # 阶段 3
│   ├── api-implement/                 # 阶段 4
│   ├── frontend-wire/                 # 阶段 5a
│   └── e2e-test/                      # 阶段 5b
│
├── docs/
│   ├── 00-getting-started.md          # 本文件
│   ├── domain/                        # 领域模型(阶段 1 产出)
│   └── api-contracts/                 # 单接口业务契约(阶段 2 产出)
│
├── openapi/
│   └── openapi.yaml                   # API 契约总入口(阶段 2 产出)
│
├── backend/                           # 阶段 4 产出
│   ├── src/{handlers,services,repositories,core,schemas}/
│   ├── migrations/
│   └── tests/{unit,contract,e2e}/
│
├── frontend/                          # 阶段 3+5 产出
│   ├── src/{api,components,pages,mocks}/
│   └── tests/e2e/
│
└── scripts/                           # 辅助脚本
```

---

## 你可能踩的坑

### "我直接让 Claude 写 API,不走 5 步行吗?"

可以,但会发生:
- 字段命名前后不一致
- 错误码乱编
- 没有 trace_id,事后排查只能猜
- 改 schema 等于重写,代价是 5 步流程的 10 倍

5 步看起来繁琐,**3 小时换 30 小时**。

### "可以跳过 domain-design 直接 api-design 吗?"

短期可以,长期不可以。没有领域模型:
- 同一概念会被起 3 个不同名字(`user_id` / `userId` / `owner`)
- 状态机散落在各个接口里,难以校对
- 加新功能时无从下手

如果项目超过 5 个实体或 15 个 API,**必须**有 domain-design。

### "可以跳过 mock-align 吗?"

如果 UI 是你手写的、字段你自己定,可以。

如果 UI 是 Claude 出的,**绝对不能跳**。Claude 给的 mock 字段是它猜的,和 OpenAPI 字段一定会不一致。这步省下 2 小时,后面会还回去 20 小时。

---

## 下一步

按这个顺序读:

1. 本文件 ✅
2. `CLAUDE.md`(项目总规则)
3. `.claude/skills/domain-design/SKILL.md`(第一个 skill)
4. 跟 Claude 说"开始做用户、版块、主题帖、回帖、标签、通知的领域设计"
