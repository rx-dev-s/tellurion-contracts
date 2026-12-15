# tasks-archive-2026-12 — 已完成任务（2026-12）

> 归档规则见 [`README.md`](README.md)：完成即归档，活跃层（[`../TASKS.md`](../TASKS.md)）只留未完成项。
> 本文件按月份合并（2026-11 起的约定），**不参与**任何 CI 校验。

## 检索索引

| ID | 标题 | 收口日期 | commit | 证据 |
|---|---|---|---|---|
| `CONTRACTS-CI-STATICCHECK-S1016` | CI Staticcheck 常红（`marketBarWire` → `MarketBarFields` 的 S1016；只改一处类型转换） | 2026-12-16 | `dfb9d17`（PR #4） | 本文件同节「施工记录」 |
| `VR-28` | V2.0 W0 契约增量（MarketBar / 特征键 / 事件 / 声明 / 边界，随 MINOR `v0.11.0`；`v0.22.0` 增量） | 2026-12-15 | `e2f8b7f` + `0824f47` / `9788082` | 本文件同节「2026-12-15 核销」 |
| `CONTRACTS-V2-V43-EVIDENCE-PACK` | V2 晋级证据的两类载荷 + 证据包三态（新增 `evidence/` 包，随 MINOR `v0.18.0`） | 2026-12-01 | 本条施工 commit + 台账 commit | 本文件同节「判据」「下游」 |
| `CONTRACTS-REQ-02 / AD-1…AD-11 裁决` | 「没填 ≠ 填了零」逐条落地（17 字段改三态 + AD-10 fail-closed，随 MINOR `v0.17.0`） | 2026-12-01 | 本条施工 commit + 台账 commit | 本文件同节「判据」「破坏验证」「下游」 |
| `CONTRACTS-REQ-02` | 「可缺失」数值/时间字段不得用值类型 + 登记式守卫（随 MINOR `v0.16.0`） | 2026-12-01 | `637e86b` + 台账 commit | 本文件同节「判据」「破坏验证」 |
| `CONTRACTS-REQ-01` | wire 结构体显式 json tag + 守卫（随 MINOR `v0.15.0`） | 2026-12-01 | `b69a08d` + 台账 commit | 本文件同节「判据」「破坏验证」 |
| `CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH` | 滑点默认单一化（paper 与引擎同取 0.001，随 MINOR `v0.14.0`） | 2026-12-01 | `eea84ad` + 台账 commit | 本文件同节「施工记录」 |
| `VR-29` | v0.13.0 契约缺口补丁（熔断阈值 / 名单 hash 下沉 / 切窗参数 tag） | 2026-12-01 | `9b9f687` / `ea01b65` / `ec5b37d` + 发版账 commit | 本文件同节「施工记录」 |
| `CT-V3-M4-MODEL-SHAPES` | 模型 / 校准 / 服务 / 评估 / 回退五形状纯形状（新增 `model/` 包，随 MINOR `v0.32.0`） | 2026-12-08 | 本条施工 commit + 台账 commit | 本文件同节「收口」「实施选择」 |
| `CT-V3-M3-LIFECYCLE-SHAPES` | 退役八态 + 边表 + Transition / Trigger 纯形状（新增 `lifecycle/` 包，随 MINOR `v0.31.0`） | 2026-12-08 | 本条施工 commit + 台账 commit | 本文件同节「收口」「两条分层澄清」 |
| `CT-V3-M3-MONITOR-SHAPES` | 五维实际 vs 预期纯形状（新增 `monitor/` 包，随 MINOR `v0.30.0`） | 2026-12-08 | 本条施工 commit + 台账 commit | 本文件同节「收口」 |
| `CT-V3-M3-DUALRUN-SHAPES` | 双跑 Spec / Tolerance / DailyRecord / DiffConclusion / AuthoritySwitch（新增 `dualrun/` 包，随 MINOR `v0.29.0`） | 2026-12-08 | 本条施工 commit + 台账 commit | 本文件同节「收口」 |
| `CONTRACTS-V3-M0-RESEARCH` | V3 M0-01 研究协议四对象下沉（新增 `research/` 包，随 MINOR `v0.25.0` + PATCH `v0.25.1`） | 2026-12-06 | 本条施工 commit + 发版账 commit | 本文件同节（收口说明）；另见 `CHANGELOG.md` `[v0.25.0]` 与 `docs/API.md` §5.12 |

---

## ✅ CONTRACTS-V2-V43-EVIDENCE-PACK ｜ V2 晋级证据的两类载荷 + 证据包三态（随 MINOR `v0.18.0`）

- **背景与依据**：`tellurion-orchestration:docs/adr/0007-evidence-assembly-ownership.md`
  （用户裁决 B：证据组装归 orchestration，core 只消费）。该 ADR 把「analytics 与 orch 各定义
  一份载荷」列为 B2 的**前置检查** —— 不收口就等于把两套口径搬进一个端点。
- **落点**：`evidence/payload.go`（`ShadowComparisonPayload` / `OOSPayload` + `Validate(runID)`）、
  `evidence/pack.go`（`Status` / `Class` / `PackItem` / `Pack` + `Validate`）、
  `conformance/wire_tags_test.go`（4 个 wire 根 + 包审计）、
  `conformance/wire_presence_test.go`（7 个必填数值字段）、`docs/API.md` §4、`docs/api-surface.txt`。
- **判据**：`go test ./evidence`（逐字段拒绝 + 三态互斥 + 空包/重复类/词表外）与
  `go test ./conformance -run TestWire` 绿；四道护栏绿；导出面 588 → 609、
  `api-surface.txt` +21 行、canonical hash 与既有向量零改动。
- **下游**：`tellurion-orchestration`（入账校验 + 证据包读面）与 `tellurion-analytics`
  （`BuildComparisonEvidence` 返回本包类型）同批切 `v0.18.0`；core 归 B3。
- **代价（如实登记）**：`OOSPayload` today 只有 orchestration 一个使用方，按本仓「≥2 仓」
  门槛属提前入册 —— 理由是三态读面把它的坐标经 `PackItem` 交给 core（B3），且它与
  `shadow_comparison` 同属一份「结论证据」口径，拆开会让两份校验再次分家。

## ✅ VR-29 ｜ v0.13.0 契约缺口补丁（三笔，随 MINOR `v0.13.0` 发出）

- **背景与依据**：
  1. `E-V36-1` 的 contracts 腿要求 `go test ./risk -run TestCircuitParams`，但该用例不存在
     —— 熔断阈值无契约形状（I-V36.P2 要求承载在 `parameter_bounds` 内，**不新增第四族**；
     ADR-046 D5）。core 的 `pkg/risk/breaker.go` 与裁剪器版本审计（I-V33.P3/P4）都在等它。
  2. 名单内容 `list_version_hash` 的规范化只有 core 一侧实现
     （`tellurion:pkg/risk/blacklist.go` 的 `DomainBlacklistListHash` + `BlacklistList.Hash()`），
     risk 侧只校验 64 位小写 hex 格式 ⇒ 两支产出/校验方只要时区表示、条目顺序或字段序差一点，
     哈希就静默对不上，而两边各自的用例都会绿（V-31.P2 / ADR-046 D4）。
  3. `domain.WalkForwardParams` 四个字段没有 json tag ⇒ 线上 snake_case 的
     `walk_forward_params` 被 `encoding/json` **整段静默丢弃**并按 250/60/60 跑
     （`DisallowUnknownFields` 也挡不住：它只拒结构体里完全没有的键）。core 侧曾用显式
     DTO（`cmd/analysis/handlers_walkforward.go`）绕开，契约本身该修。
- **落点**：`risk/parameter_bounds.go`（+`_test.go`）、`risk/snapshot.go`（注释）、
  新建 `risk/blacklist.go`（+`_test.go`）、`domain/backtest.go`、`domain/walkforward_json_test.go`；
  登记面 `docs/API.md` §4/§5.6、`docs/api-schema.md` §3.3、`docs/api-surface.txt`。
- **判据**（2026-12-01 本机实测）：
  - `go test ./risk -run TestCircuitParams -v` → PASS（旧快照缺省 / 齐备 / 部分 / `null` /
    非法值 / 进 hash 六个子用例）；
  - `go test ./risk -run TestBlacklist -v` → PASS（黄金向量 `c25143ab…`、
    换序 / 换时区 / 换源 JSON 键序同 hash、改一位必变、畸形九例拒收）；
  - `go test ./domain -run TestWalkForwardParams -v` → PASS；
  - 四条守卫：`check_api_surface` 583/583、`check_surface_freeze` 572 = 572、
    `check_contract_shape` 0、`check_release_matrix` 0；
  - **旧向量零改动**：`TestGoldenVector_SnapshotHash` 的 `14ecab86…`、
    `TestParameterBounds` 的 `873523e7…`、`broker/wire_test.go` 13 条。
- **破坏验证**（临时 worktree，逐字节还原）：
  1. `parameter_bounds.go` 的 `*c.v <= 0` → `*c.v < 0`（允许熔断阈值写 0）⇒ `TestCircuitParams` 红；
  2. `blacklist.go` 去掉三处 `.UTC()` ⇒ 黄金向量 + 时区腿 + 源键序腿三条红；
  3. `domain/backtest.go` 删掉 `json:"test_days"` ⇒ `TestWalkForwardParams_*` 两条红。
  三处均以 `git checkout --` 逐字节还原（SHA256 与改前一致），`go test ./risk ./domain` 复绿。
- **依赖与顺序**：纯加法 + 一处 tag 修正，无编译破坏。**先升读侧再产报文**：core（`pkg/risk`
  解析 + `cmd/analysis` 读切窗参数）与 risk（`internal/rule` 解析 / 名单写入自校验）先升
  `v0.13.0`，之后才产出含熔断阈值的 `parameter_bounds` 规则与 snake_case 的 WFA 报文；
  仓序 data → agent → core，其余仓各自独立提交。
- **裁决与风险（如实留痕）**：
  - 契约**不**落熔断阈值的默认常数值：契约只保证「未登记」可判定
    （`MissingCircuitThresholds`），默认松紧属消费侧策略，写进来就是替消费方拍业务常数。
  - `ListID` 不进名单内容 hash（内容寻址对象是条目；`list_id` 由快照 params 单独钉住并比对），
    已在代码注释与 `TestBlacklistListHash_ListIDNotCovered` 里写明。
  - `WalkForwardParams` 的 marshal 键名由 `TrainDays` 形态改为 `train_days`：旧格式的
    `test_window_lock` 报文在新版本下解成 0 ⇒ `OOSLock.Verify` 的 digest 比对**报错拒跑**
    （不会静默按默认值跑）。需要保留旧锁档的部署应在升级前重签。
  - 本次不加 `conformance/cases.json` 语料：两个编码的消费方都不是「契约 / core / agent」
    三侧同测面，塞进 `cases.json` 只会给 core/agent 的加载腿加一条它们不消费的用例；
    真正的对拍腿是名单 hash 的 core 实测黄金向量与 `parameter_bounds` 旧编码向量。
- **施工记录**：`9b9f687`（domain tag）→ `ea01b65`（熔断阈值）→ `ec5b37d`（名单 hash）→
  发版账 commit（登记面 + CHANGELOG + 兼容矩阵）→ annotated tag `v0.13.0`。

---

## ✅ CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH ｜ 滑点默认单一化（随 MINOR `v0.14.0` 发出）

- **背景与依据**：core 的 `CORE-V2-V40-SLIPPAGE-DEFAULT-SPLIT`（P2）实测 —— contracts 的
  `fees.DefaultSlippageRate` = `0.0001`（0.01%）且是 `DefaultAShareFees` 的默认（paper / 模拟盘），
  而引擎默认（`tellurion:pkg/backtest.DefaultSlippageRate = fees.FixedSlippageRate`）= `0.001`（0.1%）：
  **同名两义**，回测与 paper 的成本假设天然差 10 倍，报告里看不出差在哪。主任选定**方案 A：单一默认**
  （方案 B 分域改名被否，理由见下）。
- **落点**：`fees/ashare.go`（常量改为派生 + 注释订正）、`fees/ashare_test.go`（新判据 + 既有值钉子同步）、
  `conformance/cases.json`（5 条期望值）、`docs/API.md`（§4 `fees/` 两行改写 + 新增 §5.9 口径表）、
  `docs/api-surface.txt`（`check_surface_freeze -update` 重生成）、`CHANGELOG.md` v0.14.0、`README.md` 兼容矩阵。
- **判据（2026-12-01 本机实测）**：
  - `TestSlippageDefault_SingleTruth`（`go test ./fees -run TestSlippageDefault_SingleTruth` → PASS）：
    一条用例同时断言 `DefaultSlippageRate == 0.001`（引擎默认**数值**；本仓不 import core，故写字面量）、
    `== FixedSlippageRate`、`DefaultAShareFees().SlippageRate` 与 `ApplyDefaults` 同值；
  - `go build ./... && go vet ./... && go test ./... -count=1` 全 0；全仓语句覆盖 **81.5%**（门 74%）、
    `fees` 包 **100.0%**；
  - 四条守卫：`check_api_surface` 583/583、`check_surface_freeze` 572 = 572、`check_contract_shape` 0、
    `check_release_matrix` 0；
  - **旧向量零改动**：`risk` 的 `14ecab86…` / `873523e7…`、`broker` 13 条 wire、`run` 的 run_spec、
    `engine` 的 provenance / version_hash 向量断言一字未改（滑点默认不进任何 hash 口径）；
  - `docs/api-surface.txt` diff = `1 / 1`：仅 `fees/DefaultSlippageRate` 一行（`0.0001` → `FixedSlippageRate`）。
- **破坏验证**（临时 worktree `%TEMP%\tw-v40-slippage` @ `eea84ad`，用完即删，共享树只留终态）：
  把 `DefaultSlippageRate` 改回字面量 `0.0001` ⇒ `TestSlippageDefault_SingleTruth` 两条断言复红
  （`= 0.000100, want 0.001000` 与 `!= FixedSlippageRate`），`conformance` 的
  `fee-defaults/defaults` / `apply-zero` / `apply-partial` 三例同红；
  `git checkout -- fees/ashare.go` 还原后 blob hash `fe4c0b3f…` 与 `HEAD:fees/ashare.go` **逐字节一致**，两条复绿。
- **裁决与风险（如实留痕）**：
  - **方案 B（`PaperSlippageRate` / `BacktestSlippageRate`）被否**：它把「两边不一样」变成合法常态；
    要不同值的调用方**显式配置**，本仓不提供第二个默认，也不加第三个。
  - **`DefaultSlippageRate` 写成派生而非字面量**（`= FixedSlippageRate`）：两者无法各自漂移；代价是
    `api-surface.txt` 那一行记表达式而非数值 —— 与既有 `engine/DefaultMinCommission = fees.DefaultMinCommission`
    同形，数值由 `FixedSlippageRate` 那行与 `TestSlippageDefault_SingleTruth` 共同钉住。
  - **行为变更（可见）**：paper / 模拟盘的成本估算滑点 0.01% → 0.1%（10 倍，成本更保守）；
    回测引擎默认不变（本来就是 0.1%）。显式配过 `SlippageRate` 的调用方不受影响。
  - **语料改动 ≠ 动黄金向量**：`fee-defaults/*`（contracts 侧三例）与 `fee-defaults-yaml/*`
    （agent 侧两例）是**默认值探针**，常量改了什么就记什么；hash 黄金向量另账、零改动。
- **下游（发版后必须做）**：
  - `tellurion`（core）：升 pin `v0.14.0`。`pkg/backtest/constants.go` 的
    `DefaultSlippageRate = fees.FixedSlippageRate` **不用改**；要改的是
    `pkg/backtest/constants_drift_test.go:41` 的 `assert.NotEqual(fees.DefaultSlippageRate, DefaultSlippageRate)`
    —— 升 pin 后它会红，语义反转成「单一口径」断言；`docs/SPEC.md`「滑点口径」表补「全系统单一默认」。
  - `tellurion-agent`：升 pin；`pkg/ai/yaml/generator.go:194` 的注释
    （「must use DefaultSlippageRate (0.0001)」）与 `pkg/ai/yaml/generator_test.go:76` 的
    `slippage_rate: 0.00010` 断言改 `0.001`；`internal/conformance` 读同一份语料自动跟随。
- **施工记录**：`eea84ad`（代码 + 语料 + 登记面 + 发版账）→ 本条台账 commit → annotated tag `v0.14.0`。

---

## ✅ CONTRACTS-REQ-01 ｜ wire 结构体必须有显式 json tag + 守卫（随 MINOR `v0.15.0` 发出）

- **来源**：`tellurion-agent:docs/requests/CONTRACTS-REQ-01-wire-json-tags.md`（对应缺陷
  `AGENT-DEFECT-WIRE-JSON-TAG`）。事故面：`domain.WalkForwardParams` 在 v0.12.0 及以前没有 json tag，
  wire 键是 `TrainDays`；core 的 snake_case DTO 把未知键静默忽略 ⇒ 四个窗口参数落零、回落 250/60/60，
  「自定义 walk-forward 窗口」从来没生效过，且无报错、无日志。
- **分级（先扫后改）**：全仓 **20** 个结构体有导出字段缺 tag。
  - 真进 wire **2**：`dataprotocol.UnifiedDataPoint`（七字段补 snake_case）、
    `domain.ContractVersion`（`major`/`minor`；经 `ContractDescriptor.Version` 闭包命中）。
  - 内部 **18** 进 `nonWireStructs` 白名单并逐条理由：canonical hash 输入 5（`RunSpecInput` /
    `DatasetSnapshotInput` / `DateRange` / `StrategyVersionInput` / `StrategyRef`）、mapstructure 配置 2
    （`TradingConfig` / `PriceLimitConfig`）、wasm abi 进程内形状 5（`HostFnContract` /
    `HostRegionDeclaration` / `StaticDataImage` / `StaticDataSegment` / `BarEmission`）、
    进程内判定/比对 3（`InvalidReason` / `KernelCaliber` / `Compatibility`）、构造输入 2
    （`FeatureKeySpec` / `MarketBarFields`）、费率计算值对象 1（`AShareFees`）。
- **落点**：`conformance/wire_tags_test.go`（新守卫，零导出符号）、`dataprotocol/dataprotocol.go`、
  `domain/version.go`、`docs/API.md`（§4 两行 + 新增 §5.10）、`docs/api-schema.md`（新增 §3.4）、
  `AGENTS.md`（CI 步骤）、`CHANGELOG.md` v0.15.0、`README.md` 兼容矩阵。
- **判据（2026-12-01 实测）**：`go test ./conformance -run TestWireStructsHaveJSONTags -v` → PASS
  （命中真实用例，非零匹配）；`go build ./... && go vet ./... && go test ./... -count=1` 全 0；
  四条守卫 583/583、572 = 572、0、0；`api-surface.txt` **零改动**（tag 不进形状指纹）；
  hash 向量（`14ecab86…` / `873523e7…` / broker 13 条 wire / run_spec / provenance）零改动、断言未动。
- **破坏验证（四条，目录副本 `%TEMP%\tw-req01`，用完即删；共享树只留终态）**：
  1. `run.ParentWindows` 加无 tag 的 `Foo int` ⇒ 红，路径
     `run.ParentSubmitRequest.WalkForward[].Windows.Foo`（证明闭包穿指针 + 切片 + 嵌套）；
  2. 在 `ParentWindows` 嵌入字段全无 tag 的 `legacyWindows` ⇒ 红（`…Windows.legacyWindows.Bar`）；
  3. `WalkForwardParams.TrainDays` 的 tag 改 `json:"TrainDays"` ⇒ 红（键名等于 Go 字段名）；
  4. 新增无人引用、字段全无 tag 的 `run.brandNewShape` ⇒ 红（既不在闭包、也不在白名单，
     钉死「新增结构体默认不受检」）。
  四处还原后复绿。
- **风险与留痕**：两处补 tag 此前无 JSON 消费方（2026-12-01 全仓 grep 无直接 `json.Marshal` 调用点），
  故无已发报文变化；若外部私仓直接 Marshal 这两类型，键名会由 Go 名变 snake_case —— CHANGELOG 记为
  「潜在破坏（非实际破坏）」。白名单不允许「历史遗留」整块豁免，过期条目被反向核对挡红。
- **下游**：无编译/行为变化，core / agent 升 pin 即可；agent 的 `AGENT-DEFECT-WIRE-JSON-TAG` 可关闭。
- **施工记录**：`b69a08d`（守卫 + 补 tag + 登记面 + 发版账）→ 本条台账 commit → annotated tag `v0.15.0`。

---

## ✅ CONTRACTS-REQ-02 ｜「可缺失」的数值/时间字段不得用值类型（随 MINOR `v0.16.0` 发出）

- **来源**：主任派单（同族缺陷 `ArrivalPrice`：未捕获写 0 → 下游拿 0 算成本）。要求先扫全仓分级，
  明确可缺失的改三态、拿不准的挂起待裁决，守卫走**登记式**而不是自动推断。
- **扫描口径**：复用 CONTRACTS-REQ-01 的 wire 根清单 + 传递闭包，枚举 `int*` / `uint*` / `float*` /
  `time.Time` 字段（指针与 `market.Optional[T]` 记为已可缺失）。路径级 250 条（含嵌套展开重复），
  去重后按「结构体.字段」裁决。
- **分级**：
  - **明确必填 123 个字段 / 37 组** → `requiredScalarFields`，每组写明「0/零值为什么合法」；
  - **明确可缺失 1 个** → `dataprotocol.UnifiedDataPoint.VisibleAt` 改 `*time.Time`
    （文档早已写「零值 = 尚未填写」，值类型让这句话在结构上不成立；未填写从此是 `null`）；
  - **拿不准 18 个字段（AD-1…AD-11）** → `pendingScalarFields`，**本单不替业务决定语义**：
    `OrderRequest.LimitPrice`、`OrderState.AvgFillPrice`、`BacktestRequest.InitialCapital`、
    `BacktestRequest.RiskFreeRate`、`WalkForwardParams.*`（4）、`ParentWindows.*`（4）、
    `Dividend.PayDate`、`Stock.MarketCap`、`BacktestResult.MaxDrawdownDate`、
    `MarketRegime.Sentiment`、`ParameterBounds.DailyTurnoverCap`、`IndexConstituent.OutDate`。
- **落点**：`conformance/wire_presence_test.go`（新守卫，零导出符号）、`dataprotocol/dataprotocol.go` +
  单测（`TestVisibleAt_MissingIsNotZeroTime`）、`docs/API.md`（§4 一行 + 新增 §5.11 含 AD 表）、
  `docs/api-schema.md`（§3.5）、`AGENTS.md`（CI 步骤）、`CHANGELOG.md` v0.16.0、`README.md` 兼容矩阵、
  `docs/api-surface.txt`（1 行形状变更，`-update` 重生成）。
- **判据（2026-12-01 实测）**：`go test ./conformance -run TestWireScalarFieldsDeclared -v` PASS；
  `go test ./dataprotocol -run TestVisibleAt -v` PASS；`go build ./... && go vet ./... && go test ./... -count=1`
  全 0；四条守卫 583/583、572 = 572、0、0；`api-surface.txt` diff = `1 / 1`（仅 `UnifiedDataPoint` 的
  `VisibleAt time.Time` → `*time.Time`）。
- **破坏验证（四条，目录副本 `%TEMP%\tw-req02`，用完即删）**：
  1. `broker.Cash` 加未登记 `Extra int` ⇒ 红（「所在结构体已登记必填清单，但本字段不在清单里」）；
  2. 登记表写一个不存在的字段 ⇒ 红（「不是 wire 闭包里的数值/时间字段，条目过期」）；
  3. 删掉 `pendingScalarFields` 的 `market.Stock.MarketCap` ⇒ 红（待裁决字段不能悄悄消失）；
  4. 加 `TempOpt *float64` 并同时登记为必填 ⇒ 红（「已改成可选表达：条目过期，必须删除」）。
  四处还原后复绿。
- **风险与留痕**：`visible_at` 的「未填写」编码由 `0001-01-01T00:00:00Z` 变 `null`；全仓无非测试调用点
  直接 Marshal 该结构体（data 仓只用 `DataType*` 常量 + 本地镜像），记为**潜在破坏**。
  `ToJSON` / `DeduplicateKey` / connector 语料 / 全部 hash 向量零改动。
  **AD-1…AD-11 挂起**：裁决后二选一（改三态 或 迁入必填登记）；AD-5（walk-forward 窗口）与
  AD-4（风险利率）会同时牵动 core 的「0 = 取默认」分支与 agent 的请求构造，必须三仓同批。
- **施工记录**：`637e86b`（守卫 + VisibleAt 改指针 + 登记面 + 发版账）→ 本条台账 commit →
  annotated tag `v0.16.0`。

---

## ✅ CONTRACTS-REQ-02 / AD-1…AD-11 裁决 ｜「没填 ≠ 填了零」（随 MINOR `v0.17.0` 发出）

- **来源**：主任对 REQ-02 挂起的 18 个待裁决字段逐条裁定。原则一句话：**「没填」与「填了零」是两件事**，
  只要两者在业务上可能不同就必须能区分；**「0 = 取默认」这种便利一律不准留**（= walk-forward 窗口失效同族）。
- **裁决与落点**：
  - 改三态 **17 个字段**：`OrderRequest.LimitPrice`（AD-1，含限价/市价交叉校验）、`OrderState.AvgFillPrice`
    （AD-2，含状态交叉校验）、`BacktestRequest.RiskFreeRate`（AD-4）、`WalkForwardParams.*` 4 个与
    `ParentWindows.*` 4 个（AD-5，nil = 默认，显式 0 ⇒ 400）、`Dividend.PayDate`（AD-6）、
    `Stock.MarketCap`（AD-7）、`BacktestResult.MaxDrawdownDate`（AD-8）、`MarketRegime.Sentiment`（AD-9）、
    `ParameterBounds.DailyTurnoverCap`（AD-10）、`IndexConstituent.OutDate`（AD-11）。
  - 保持必填 1 个字段：`BacktestRequest.InitialCapital`（AD-3）——值类型 + `Validate` 拒 `<= 0`，
    「不填就 1e6」的默认删除。
  - 新增 5 个 `Validate`：`OrderRequest` / `OrderState` / `BacktestRequest` / `WalkForwardParams` / `ParentWindows`。
- **AD-10 是 fail-closed**：`daily_turnover_cap` 缺键 / `null` = **未配置 ⇒ 拒跑**（`ErrInvalidParams`），
  不是「不限」；`0` 也不是「不限」而是非法。该口径同时写死在字段注释、`docs/API.md` §5.11、
  `docs/api-schema.md` §3.5，并有 `TestDailyTurnoverCap_FailClosed_AD10` 挡着。
- **守卫变化**：删除 `pendingScalarFields` 第三档 —— 「待裁决」不是终态。改为二选一，
  登记表 38 组 / 124 字段。
- **判据（2026-12-01 实测）**：`go build ./... && go vet ./... && go test ./... -count=1` 全 0；四条守卫
  588/588、577 = 577、0、0；`api-surface.txt` diff = `16 / 11`（5 个方法行 + 11 处字段类型）。
- **破坏验证（五条，目录副本 `%TEMP%\tw-ad17` 用完即删；副本内 `TestReleaseTagShipsCorpus` 因缺 `.git` 红，属伪影）**：
  1. AD-10 去掉 nil 分支（实现成「不限」）⇒ `TestDailyTurnoverCap_FailClosed_AD10` 红；
  2. `InitialCapital` 改 `*float64` ⇒ `TestWireScalarFieldsDeclared` 红（「已改成可选表达：条目过期」）；
  3. `broker.Cash` 加未登记 `ExtraZero int` ⇒ 红（「本字段不在清单里」）；
  4. 登记表 `Available` 写成 `Availble` ⇒ 红（「不是 wire 闭包里的数值/时间字段」）；
  5. 把已可选的 `LimitPrice` 登记进必填 ⇒ 红（「已改成可选表达」）。五处还原后复绿。
- **下游**：`AD-4` / `AD-5` 必须 **core + agent 同批**（报文同一份）。逐仓文件清单见 `CHANGELOG.md` v0.17.0「下游」段。

## ✅ VR-28 ｜ V2.0 W0 契约增量（MarketBar / 特征键 / 事件 / 声明 / 边界）（随 MINOR `v0.11.0` 发出；`v0.22.0` 增量）

> **2026-12-01 裁决**：上条「本仓不新立单」的**前提已变**。`tellurion-docs:docs/design/v2-0-implementation-design.md` §2.2 W0 施工单把 8 个形状显式派到本仓，且每个形状都有 ≥2 消费仓（`MarketBar`/事件 = core + data；`FeatureKey`/目录 = core + agent + strategy；`StrategyManifest` = core + strategy；`parameter_bounds` = core + risk；`IntentEnvelope`/`TimedValue` = core + agent）。按上条自己写的「≥2 仓确需共享」门槛，本仓**接单**；「不新立单」只对未达门槛的 5+1/选包结果继续有效。

- **背景与依据**：V-28.P1/P2/P3/P5/P6、V-18.P1、V-19.P1、V-23.P2、V-02.P2、V-29.P1/P4、V-33.P2；ADR-044 D2（一套事件词汇）、ADR-046 D1（只增三个可选规则族）、ADR-047 D2（不改 `run_spec_hash` 口径）。
- **落点**：`domain/market/marketbar.go`、`domain/market/event.go`、`domain/market/unit.go`、`domain/feature.go`、`domain/timed.go`、`domain/version.go`、`domain/intent.go`、`run/manifest.go`、`risk/parameter_bounds.go`、`engine/provenance.go`（只加可选帧）、`conformance/cases.json` + `conformance/marketbar_test.go`。
- **判据**：`TestMarketBar` / `TestNullSemantics` / `TestStandardEvent` / `TestFeatureKey` / `TestContractVersioning` / `TestTimedValue` / `TestIntentEnvelope` / `TestManifest` / `TestParameterBounds` / `TestRunSpecHashManifest` / `TestMarketBarContract`；另 `risk/snapshot_test.go` 的 `14ecab86…` 旧向量与 `engine` 历史向量必须**不改断言仍绿**（口径未变的证据）。
- **依赖与顺序**：本仓先发（core / data / agent / strategy 的 W0 条目都 import 本仓新符号）；本仓导出面 391 → 574，`docs/api-surface.txt` 已 `-update`，`docs/API.md` 机器核对区已补齐。
- **裁决与风险**：`V-12.P1`（W2）写的是 `contracts:engine/event.go`，与 `V-18.P1`（W0）的 `domain/market/event.go` 指向同一套词汇 —— 按 ADR-044 D2「只允许一套名字」取 W0 落点，`V-12.P1` 施工时**只做消费侧接线，不得另建第二套事件类型**（W2 开工前先复核本条）。`RunSpecInput.StrategyManifestHash` 采用「空值不写帧」，历史 hash 不变；若下游要求「无声明即拒绝」，那是执行侧启动校验（core `pkg/strategy`）的职责，不在契约编码里做。
- **2026-12-01 增量（`v0.22.0`）**：`parameter_bounds` 补可选 `participation_cap`（`*float64`，`(0,1]`；I-V34 流动性门的上限来源）。三态：`nil` = **未登记**（门不在适用集，不启用、不拒跑、不 503，也禁止读成「无限」）、`(0,1]` = 上限、显式 `0`/负/NaN/Inf/`>1` = 非法；**不得用 `daily_turnover_cap` 顶替**（量纲不同）。判据 `TestParticipationCap_ThreeState_AD10`；旧向量 `873523e7…` / `14ecab86…` / `63d60b0f…` 零改动。**发布顺序**：本仓打标推送 → core 升 pin（`DisallowUnknownFields` 下不得反向）→ risk 服务零代码改动。


**2026-12-15 核销（只回写台账、不改代码）**

- **tag / commit**：`v0.11.0` → `0824f47`（2026-12-01，release commit「W1-01 发版账 v0.11.0」）、`v0.22.0` → `9788082`（2026-12-01，`parameter_bounds.participation_cap` 增量）；两个 tag 均已在远端。
- **W0 判据（`e2f8b7f` 实跑，2026-12-15 复核）**：11 条判据用例全绿 —— `TestMarketBar` / `TestNullSemantics` / `TestStandardEvent` / `TestFeatureKey` / `TestContractVersioning` / `TestTimedValue` / `TestIntentEnvelope` / `TestManifest` / `TestParameterBounds` / `TestRunSpecHashManifest` / `TestMarketBarContract`（`go test ./... -run '...' -count=1`，`domain` / `domain/market` / `conformance` / `risk` / `run` 均 `ok`）。
- **护栏（`e2f8b7f` 实跑）**：`check_api_surface` 574/574 ✅、`check_surface_freeze` 563 = 563 ✅、`check_contract_shape` ✅；`check_release_matrix` 在该提交上因**当前** tag 集合已含 `v0.12.0+`（旧提交的 CHANGELOG / 矩阵尚未收录）而伪红，`v0.11.0` 自身在 CHANGELOG 与兼容矩阵中均有对应条目（发版提交 `0824f47` 上 `check_api_surface` 576/576、`check_surface_freeze` 565 = 565、`check_contract_shape` 均绿）。
- **增量复核**：`v0.22.0` 的 `risk/parameter_bounds.go` 含 `ParticipationCap *float64` + `(0,1]` 校验（`git show v0.22.0:risk/parameter_bounds.go`）。

---

## 2026-12-16 台账瘦身搬入（V3.0 M3 / M4 契约单与 M0 研究协议）

#### 2026-12-08 V3.0 M3 契约增量（三单，已授权施工）

> 来源：`tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4（字段级契约）、§5（身份与 canonical）、§9（T1 / T7 / T11）；用户 2026-12-08 授权 M3 施工（D-1~D-7 按设计落笔）。三单均只加纯形状 + `Validate` + canonical，不持状态、不写 DB、不改 M2 既有 golden。

##### `CT-V3-M3-DUALRUN-SHAPES` ｜ 双跑 Spec / Tolerance / DailyRecord / DiffConclusion / AuthoritySwitch [P0] ✅ 2026-12-08（`v0.29.0`）

- **① 目标**：新增 `dualrun/` 包，冻结双跑五组纯形状 + `Validate` + canonical/hash，供 orchestration / core / analytics 共用（设计 §4.1）。
- **② 上下文**：M2 已发 `v0.28.0`；canonical 复用仓内既有原语（不新写第二套）；域标签：`tellurion.dualrun.spec/v1`、`tellurion.dualrun.tolerance/v1`、`tellurion.dualrun.daily/v1`、`tellurion.dualrun.authority_switch/v1`（设计 §5）。
- **③ 要求**：① `Spec` 16 必填字段，`dual_run_id` 32 hex、两定义 hash 64 hex、`authority_freeze_id` 缺失即拒，`spec_hash` 不入自身 canonical；② `Tolerance` 五维（returns/exposure/fills/risk/stability）每维 ≥1 条、`abs/rel` 不同时为 0、`min_samples ≥1`、`(dimension,metric)` 不重复且升序入 canonical；③ `DailyRecord` 的 `DiffConclusion` 四值闭集，`inconsistent_attributed` 必带四类归因（cost/timing/constraint/approximation，去重升序），`inconclusive` 必带 reason，`consistent` 不得带 `exceed_items`，任一链 `status != ok` ⇒ `unavailable`；④ `AuthoritySwitch` append-only 形状：`from/to` hash + `from_freeze_id` + `dual_run_id` + `diff_ref/hash` + `candidate_evidence_id` + 人类 approver + `rollback_to == from_freeze_id`。
- **④ 约束与非目标**：不引业务依赖、不持状态、不写 DB；不改 `evidence/bundle.go` 的 7 类与既有 golden；不建第二套 canonical；未知枚举 / 未知字段 / 非 v1 一律拒。
- **⑤ 验收**：`go build ./...`、`go vet ./...`、`gofmt -l .`（空）、`go test ./... -count=1 -p 1` 全绿；golden 向量手工 canonical 对拍；`spec_hash` / `tolerance.content_hash` / `switch_hash` 可复算；发 tag 前跑仓内四道护栏（api surface / release matrix / contract shape / surface freeze）。破坏验证 3 条（容差改值不换 hash / 未知结论放行 / `unavailable` 折 `absent`），独立 worktree 真做。
- **⑥ 边界**：只做 `tellurion-contracts/dualrun`；orchestration / core / analytics 的消费接线各自单，本仓不改消费者 pin。
- **收口（2026-12-08，`v0.29.0`）**：`dualrun/` 6 源文件 + 5 测试文件落地；导出面 848 → 899（+51），`api-surface.txt` 既有行零改动；四条 golden 由独立手写 canonical 串复算后写死；破坏验证 3 条在隔离 worktree 真做真还原。与设计的三处实施选择（`equity *float64`、集合排副本、`inconclusive/unavailable` 均强制 reason + `from != to`）已写入 `docs/API.md` 包节。下游消费接线：orchestration T2 / core T3 / analytics T4 各自单。

##### `CT-V3-M3-MONITOR-SHAPES` ｜ 五维实际 vs 预期纯形状 [P1] ✅ 2026-12-08（`v0.30.0`）

- **① 目标**：新增 `monitor/` 包：`ActualVsExpected` / `Dimension` / `MetricPair`，恰好五维（设计 §4.2）。
- **② 上下文**：指标计算归 core（ADR-048），本仓只冻结跨仓形状；三态 `present/absent/unavailable` 与 M2 bundle 同口径；域标签 `tellurion.monitor.actual_expected/v1` 与 `…actual_expected_id/v1`（设计 §5）。
- **③ 要求**：`dimensions` 恰好 5 条按名升序，缺维即拒（组装腿 bug，不是 `absent`）；`present` 每维 `actual_ref` + `expected_ref` 必须带 `scheme://` 与 hash；`unavailable` 不得带任何数值；`coverage` 三值 `complete/incomplete/unavailable`；`snapshot_id` 由 canonical 派生，`content_hash` 排除自身与 `snapshot_id`。
- **④ 约束与非目标**：不算指标、不写库、不改 EvidenceBundle v1；不新增第二套三态。
- **⑤ 验收**：build / vet / gofmt / test 全绿；golden；破坏验证 2 条（缺维补 0 / `unavailable` 降 `absent`）。
- **⑥ 边界**：只做 `tellurion-contracts/monitor`；core 计算与 analytics 报告各自单。
- **收口（2026-12-08，`v0.30.0`）**：`monitor/` 2 源文件 + 2 测试文件落地；导出面 899 → 925（+26），`api-surface.txt` 既有行零改动；golden 由手写 canonical 串独立复算后写死；`conformance` 登记三个 wire 根；破坏验证 2 条在隔离 worktree 真做真还原。实施选择（`absent`/`unavailable` 必须空 metrics、`delta` 自洽、`ToleranceStatus` 三值由本包定义、维度名复用 `dualrun.Dimension` 词表）已写入 `docs/API.md` 包节。下游消费：core T8 / analytics T9 / orchestration T10 各自单。

##### `CT-V3-M3-LIFECYCLE-SHAPES` ｜ 退役八态 + 边表 + Transition / Trigger 纯形状 [P1] ✅ 2026-12-08（`v0.31.0`）

- **① 目标**：新增 `lifecycle/` 包：8 态 + 合法边表 + `Transition` + `Trigger` + 八类触发词表 + `Validate` + canonical（设计 §4.3、§8.3）。
- **② 上下文**：退役账归 strategy（D-6），本仓只冻结形状与边表；触发只产事件不迁移；域标签 `tellurion.lifecycle.transition/v1`、`tellurion.lifecycle.trigger/v1`（设计 §5）。
- **③ 要求**：只允许设计 §8.3 的边，缺边即拒；`reason` / `actor` / `approver` 必填且 `agent:` 身份不得作 approver；`evidence_refs` ≥1 且均为 `scheme://`；退役 / 取代必带 `freeze_id`；`rollback_to` 必须为该定义历史上出现过的非终态；`Trigger` 形状上**不得携带 `to`**。
- **④ 约束与非目标**：不持状态、不写库、不自动迁移；不定义状态求值算法（当前态由 strategy 从最新迁移行派生）。
- **⑤ 验收**：build / vet / gofmt / test 全绿；golden；破坏验证 3 条（跳级放行 / 缺 reason 放行 / 触发带 `to` 放行）。
- **⑥ 边界**：只做 `tellurion-contracts/lifecycle`；strategy 生命周期账与 orchestration 再验证评估器各自单。
- **收口（2026-12-08，`v0.31.0`）**：`lifecycle/` 4 源文件（`lifecycle.go` / `transition.go` / `trigger.go` / `wire.go`）+
  4 测试文件落地；导出面 925 → 963（+38），`api-surface.txt` **+38 行、既有行零改动**（914 → 952 行指纹）；
  两条 golden 由**手写 canonical 串**独立复算后写死（`transition` = `1f713969…`、`trigger` = `dac895e8…`）；
  边表用「代码 18 条 ↔ 手抄 18 条」双向对拍 + 8×8 = 64 个组合穷举。
  验收：`go build ./...` / `go vet ./...` / `gofmt -l .`（空）/ `go test ./... -count=1 -p 1` 全绿，
  四道仓内护栏（`check_api_surface` / `check_surface_freeze` / `check_contract_shape` / `check_release_matrix`）全 0。
  破坏验证 3 条在**隔离 worktree** 真做真还原（跳级放行 / 缺 reason 放行 / 触发带 `to` 放行），各贴红后复绿。
- **两条分层澄清（本单落笔，后续与设计冲突以本条为准直到设计升版）**：
  1. **`rollback_to` 的历史性校验不在契约层**：设计 §4.3 规则 5 要求「必须是该定义历史上出现过的状态」，
     需要读迁移账（本包零状态）。本包只判「合法且**非终态**」；历史性（以及「回退本身也要走合法边」）
     归 strategy T12 在落账时校验 —— 契约层判不了，硬判等于伪造一份历史副本。
  2. **`superseded` 的后继定义引用 v1 不加字段**：用 `evidence_refs` 里的 `strategy-definition://<坐标>`
     携带后继定义；`freeze_id` 是**新定义**的冻结点（与 `frozen.ComputeFreezeID` 同口径的 32 位小写 hex），
     不是旧链的。若将来要结构化的 `successor_definition_hash` 字段，是一次显式 MINOR + 设计升版，不在本单夹带。

#### 2026-12-08 V3.0 M4 契约增量（单，已授权施工）

> 来源：`tellurion-docs:docs/design/v3-0-m4-implementation-design.md` §5（字段级契约）、§6（身份与 canonical）、D-2 / D-5 / D-7；用户 2026-12-08 授权 M4（D-1~D-8 已批准）。本单只加纯形状 + `Validate` + canonical，不持状态、不写 DB、不改 M2/M3 既有 golden。

##### `CT-V3-M4-MODEL-SHAPES` ｜ 模型 / 校准 / 服务 / 评估 / 回退五形状纯形状 [P1] ✅ 2026-12-08（`v0.32.0`）

- **① 目标**：新增 `model/` 包，冻结可选模型与 challenger 的五个纯形状 + `Validate` + canonical/hash，供 strategy / orchestration / analytics / core 共用（设计 §5）。
- **② 上下文**：M3 已发 `v0.31.0`；canonical 复用 `canonical/` 既有原语（不新写第二套）；五条域标签：`tellurion.model.artifact/v1`、`tellurion.model.calibration/v1`、`tellurion.model.serving/v1`、`tellurion.model.evaluation/v1`、`tellurion.model.fallback/v1`（设计 §6）。
- **③ 要求**：① `ModelArtifactRef` 绑 `definition_hash` + `artifact_hash`（派生、不与定义身份混同），`model_family` 五值闭集、`format` 拒 `plugin`、三坐标 `scheme://`；② `CalibrationRecord` 方法三值闭集、`params` 确定性、`calibration_hash` 不含自身；③ `ServingConfig` 必填 `determinism_seed`、`fallback_policy_ref` 必须指向 `policy_id + hash`；④ `ModelEvaluation` 的 `baseline_ref` / `protocol_ref` 必填（无预注册协议不得评估），`passed` 必带扣费后增量与非空 OOS 指标、`unavailable` 不带任何数值、`inconclusive` 必带 reason、`failed` 与 `passed` 分离；⑤ `FallbackPolicy` 三个 `on_*` 均落 `baseline` / `reject` / `last_known_good:<64hex>`，空值拒（禁止静默保持当前输出）。
- **④ 约束与非目标**：不训练 / 不推理 / 不评估 / 不回退执行；不持状态、不写库、不读时钟；不扩 EvidenceBundle v1 的 7 类；不建第二套 canonical；不预造族内字段（留在 `extension`）；未知枚举 / 未知字段 / 未知族一律拒。
- **⑤ 验收**：`go build ./...`、`go vet ./...`、`gofmt -l .`（空）、`go test ./... -count=1 -p 1` 全绿；五条 golden 由本包实算后写死；四道仓内护栏（`check_api_surface` / `check_surface_freeze` / `check_contract_shape` / `check_release_matrix`）全 0；破坏验证 3 条（改字节不换 hash / 未知族类放行 / `unavailable` 带数值放行）在隔离 worktree 真做真还原。
- **⑥ 边界**：只做 `tellurion-contracts/model`；strategy 存储（T2）/ orchestration 预注册与证据（T3）/ core 基线与推理宿主（T4）/ analytics 报告（T5）各自单，本仓不改消费者 pin。
- **收口（2026-12-08，`v0.32.0`）**：`model/` 4 源文件（`model.go` / `shapes.go` / `validate.go` / `canonical.go` / `wire.go`）+ 3 测试文件落地；
  导出面 963 → 1008（+45），`api-surface.txt` **+45 行、既有行零改动**（952 → 997 行指纹）；
  五条 golden（artifact `a873ef54…`、calibration `bcfd4f32…`、serving `7f0da66c…`、evaluation `702d2fb8…`、fallback `fabc59df…`）由本包实算后写死；
  `conformance` 登记五个 wire 根（闭包带出 `OOSMetric`）+ 审计包 + 两处必填数值（`model.ServingConfig.DeterminismSeed` / `model.OOSMetric.Value`）。
  验收：`go build ./...` / `go vet ./...` / `gofmt -l .`（空）/ `go test ./... -count=1 -p 1` 全绿，四道仓内护栏全 0。
  破坏验证 3 条在**隔离 worktree** 真做真还原（改字节不换 hash 放行 / 未知族类放行 / `unavailable` 带数值放行），各 `exit=1` 后复绿。
- **实施选择（本单落笔，后续与设计冲突以本条为准直到设计升版）**：
  1. **派生身份口径**：五条 `Compute*` 均按设计 §6「排除自引用字段」实现 —— `artifact_hash` / `calibration_hash` / `serving_id` / 两个 `content_hash` 都**不进自身 canonical**，由 body 派生；`Validate` 复算比对。
  2. **族内扩展用字符串键值**：`extension` / `params` 定为 `map[string]string`（键 `[a-z0-9_]`），复杂族内参数由族代码 JSON 编码成字符串 —— 保证 canonical 确定性、不随结构体猜字节。
  3. **回退动作编码**：`on_*` 为字符串，`last_known_good` 的版本锚以 `last_known_good:<64hex>` 前缀携带（设计 §5.5 未给独立字段，本单不擅自加列）；空值拒以保证「默认基线」只有一种编码。
  4. **`passed` 收紧**：除设计要求的扣费后增量外，本单额外要求 `passed` 带非空 `oos_metrics` 与非空 `reason`（「相对简单基线有预注册 OOS」在形状层的机械表达）；`failed` 不强制 reason。

#### ✅ CONTRACTS-V3-M0-RESEARCH ｜ V3 M0-01 研究协议四对象下沉（2026-12-06，`v0.25.0`）
> 已收口：新增 `research/` 包（76 符号，导出面 630 → 706），落 `ResearchSpec` /
> `UniverseSpec` / `LabelSpec` / `ResearchProtocol` + `ProtocolRef` / `ResearchContext`
> + `Scalar` / `WFAPlan` + 冻结词表 + 严格 `Validate` / `Parse*` + 五条版本化域标签
> canonical/hash（排除 `content_hash` / `frozen_at`；数字 ≤6 位小数；时间戳 UTC 秒级 `Z`）。
> 复用 `run.PurgeEmbargoSpec` / `engine.FillTiming`，**不复制**切窗 / 锁档 /
> purge-embargo / 指标 / 证据账算法；M0 只允许 `retrospective_replay` + `research_only`
> + `pit_assertion=not_asserted`。引用分四类（对象 / 版本化外部 / 可空外部 / 来源）。
> 判据：黄金向量 + 数组排序 + 数字/时间归一 + 严格解码未知键 / 未知枚举 / 非 v1 /
> hash 缺失与漂移全绿；`build` / `vet` / `test ./...` 与四条 `tools/check_*` 全 0；
> 仓外临时模块 `go get …/research@v0.25.0` + `go run` 实测可解析。下游（data /
> analytics / orchestration / agent）并行接线，本仓**不改消费者 pin**。详见
> `CHANGELOG.md` `[v0.25.0]` 与 `docs/API.md` §5.12。

#### ✅ CONTRACTS-V2-V43-EVIDENCE-PACK ｜ V2 晋级证据的两类载荷 + 证据包三态（2026-12-01，`v0.18.0`）

> 已收口并归档：原文、判据、下游与代价见
> [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) 同 ID 节。
> 一句话：新增 `evidence/` 包（21 符号，导出面 588 → 609），把 `shadow_comparison` /
> `oos` 两类结论证据的键与校验从 analytics 与 orch 各自的实现收口到契约层，并钉死证据包三态
> （`Pack.Validate` 拒空 items）。消费接线：orchestration（入账 + 证据包读面）、
> analytics（构造器）、core（B3）。

---

## 2026-12-16 台账归档搬入（CI Staticcheck 单）

> 同批（2026-12-16）已收口 ✅ 自 `docs/TASKS.md` 逐字搬运，未改写、未重算证据；检索索引见本文件顶部表。

#### ✅ CONTRACTS-CI-STATICCHECK-S1016 ｜ CI Staticcheck 在 main 上常红（`marketBarWire` → `MarketBarFields` 建议转换）— 2026-12-16 收口

**施工记录**

- **改了什么**：只改 `domain/market/marketbar.go` 的 `(*MarketBar).UnmarshalJSON` 一处 —— 14 字段的 `MarketBarFields{...}` 结构体字面量（逐字段抄 `w`）换成类型转换 `MarketBarFields(w)`，并留两行注释说明「线格式与构造输入同名同类型、仅 json tag 不同」与「任一侧字段漂移即编译不过」。这是 S1016 的标准修法：两结构体字段名/类型/顺序完全一致（`marketBarWire` 仅多 json tag，tag 在结构体转换中不参与比较），转换合法且语义等价；**不是**刻意不同的字段集，故不写 `//lint:ignore`。
- **未动**：导出面零变更（`check_api_surface` / `check_surface_freeze` 均未触发基线更新）、wire 字节零变更（字段集与 json tag 一字未改，编码/解码路径不变）、未改任何 golden / `api-surface.txt` / CI 配置 / staticcheck 版本（仍 `v0.8.2`）。
- **复现（修前）**：`go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` → 唯一 finding `domain/market/marketbar.go:287:27: should convert w (type marketBarWire) to MarketBarFields instead of using struct literal (S1016)`，`exit status 1`；全仓仅此一处 S1016，无其他 finding。
- **验证（修后）**：同一命令 `STATICCHECK_EXIT=0`（零输出）；`gofmt -l` 空；`go build ./...` 0；`go vet ./...` 0；`go test ./... -count=1` 全包 `ok`（`TEST_EXIT=0`）；四道护栏 `check_api_surface` / `check_release_matrix` / `check_contract_shape` / `check_surface_freeze` 均 `EXIT=0`。
- **环境注记**：`conformance` 的 `TestReleaseTagShipsCorpus` 要求本地有 `vX.Y.Z` tag；沙箱初次 clone 未取 tag 时该用例会红。`git fetch --tags origin` 后复跑即绿 —— 属环境缺 tag，与本次改动无关，CI（完整 checkout + tags）不受影响。
- **边界遵守**：只在本仓；未改消费方 pin、未发版（无契约变更）。
