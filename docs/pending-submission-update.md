# 待审投稿更新路径核验

当前进展：旧0.1.0已由独立审核方驳回，读回确认后已正常提交0.1.1。新回执 `dd570c9f-5688-4a8f-a8b0-96c4fdca91a6`，pending；详见 [投稿回执](publication-receipt.md)。下文保留状态规则的原始核验依据。

核验日期：2026-12-29。目标为 `imou@0.1.0`，任务提供的待审回执为 `1e00f73b-7235-4a82-befc-ac21a19a5ce1`。本轮仅只读检查拥有源码和 Publisher 1.5.0，不调用正式投稿、审批或退回接口；该回执当前在线状态仍应由主执行者用普通投稿身份读取确认。

## 结论

**普通投稿者不能原位修改 pending 的 image、version 或其他完整 manifest 字段。现有 0.1.0 pending 也会阻止同一 plugin_id 的 0.1.1 新投稿。** 不能通过 PUT、管理员管理接口、改变插件 ID、覆盖旧 OCI tag 或重复提交绕过。

正常路径：由独立审核方按正常审核流程先将旧 0.1.0 回执退回；投稿者读回确认为 `rejected`，并确认没有该插件其他 pending/approved 版本后，使用 `submit_plugin` 提交 **同一个 plugin_id=imou、新 version=0.1.1** 和新不可变镜像摘要。服务端创建新的待审回执，旧回执仍保留 rejected 和原始 manifest；不存在让旧回执直接改指向新版制品的普通操作。

当前工作受此审核前置条件阻塞。审核/退回不在本代理授权范围，不能自行执行。新版合规镜像及投稿清单可先完成并固定；在旧回执仍 pending 时不能先投一次探路。若状态已变 approved，应停止沿用“首次被拒后”路径，按下表重新选择。

| 当前读回状态 | 普通投稿者应做什么 | 服务端约束 |
| --- | --- | --- |
| 0.1.0 pending | 保留新版材料，等待独立审核方退回 | 同 ID 新版本被 pending 阻止；原位改 manifest 为 409 |
| 0.1.0 rejected，且无其他 pending/approved | `submit_plugin` 提交 0.1.1 | 入口为首次/首次被拒后新版本；创建新待审回执 |
| 存在 approved，且无 pending，仍为同发布者 | `update_plugin_version` 提交更高版本 | 必须严格高于最新 approved；分类须与当前相同 |
| 已有 0.1.1 同发布者同 manifest | 查询并复用其回执 | 完全相同 manifest 的重试幂等返回原记录 |
| 已有 0.1.1 同发布者不同 manifest | 停止并查明差异 | 不允许同版本替换，即使 rejected 也不能变更其原 manifest |

## 真实路由与字段

Publisher 1.5.0 源码 `tools/plugin-publisher-mcp/src/server.js:145-157`：

- `submit_plugin` → `POST /api/market/plugins`。
- `update_plugin_version` → `POST /api/market/plugins/imou/versions`。
- `get_plugin_review_status` → `GET /api/market/plugins/imou/versions/0.1.0`，查询按当前发布者隔离，不能传 publisher 冒认。

`services/market-service/internal/handler/plugin.go:25-39` 注册这些接口。只有 category 有独立修改入口，**不能修改 image**；其请求仅 category/expected_category/expected_status。这里没有 pending manifest 的 PUT/PATCH/withdraw 路由。admin 审核接口受 admin 身份限制，数据库亦禁止 publisher=reviewer；此处只作权限证据，不作为投稿者操作路径。

0.1.1 manifest 必填字段是 `plugin_id`、`version`、`name`、`summary`、`repository_url`、`documentation_url`、`image`、`architectures`、`license`。带 `category=device`；可选 `changelog`、`content`。`image` 必须为 `registry/namespace/image@sha256:64位小写摘要`，不能只用 tag。源码没有额外 checksum、submission_id 或 replacement_id 字段可供替换；schema `additionalProperties=false`。公开资料使用真实 0.1.1 许可和安装条件，不把内部审批或测试进度写入公开内容。

## 幂等与状态证据

`services/market-service/internal/repo/plugin.go`：

- 第 44-46 行按 plugin_id 获取事务级锁。
- 第 48-56 行先找同 publisher/plugin_id/version；manifest 经解析规范化后 `reflect.DeepEqual` 才返回原回执，否则 `ErrPluginConflict`（HTTP409）。因此不是按请求自带 UUID 幂等，也不能只比较镜像摘要。
- 第 65-78 行仅查 pending/approved；任意 pending 阻止新版本。无这两类记录时，首次投稿入口可以继续；update 入口则404。已有 approved 时仅允许其发布者通过 update 入口提交严格更高的语义版本，且分类不变。
- 第 83-88 行 INSERT 新版本回执并提交，不 UPDATE 原 manifest。
- 第 91-93 行审核仅改变 pending 的状态、审核人、时间和意见，保留旧 manifest。

`migrations/017_plugin_publications.sql`：同(plugin_id,publisher,version)唯一；同 plugin_id 仅一个 pending；publisher 不得等于 reviewer。同版本完全相同清单重试不会产生新待审；失败/超时后先查询原 plugin_id/version，不更换 ID 或版本重投。

## 主执行者下一步

1. 固定并模拟回归新版 0.1.1 OCI digest，确认镜像包含 SDK LICENSE 和 LICENSE_SCOPE.md。
2. 普通投稿身份读回 0.1.0，核对完整回执 ID、状态、旧 image 和发布者；只读保存响应。
3. 若仍 pending，报告已备齐材料、等待独立审核方正常退回。本次不自行退回，也不自动向别人发消息。
4. 退回后再次查询，按上表选择入口；使用固定的同一份 0.1.1 manifest 预检并提交一次。
5. 按 imou/0.1.1 读回新的 pending 回执，逐字段核对 image digest、version、architectures、license、category，并保留旧 0.1.0 rejected 回执作为历史。只有新版本获独立审批后才报告上架。

## 证据固定与边界

拥有源码 HEAD：`aa97d71273919fdaaf9e4a6f85748f280a6759fe`，检查时工作区 clean。复制的只读源码、schema、migration、Publisher 1.5.0 AGENT.md/package.json 及逐文件 SHA-256 位于 `.local/followup/horizon/`，总索引为 `evidence.json`。

本地已分发 `Horizon-Plugin-Publisher-MCP-1.5.0.zip` SHA-256 为 `5d3b9908fc2849d86f1a058ab583e4484a347d968935a416dad91e775cfe8fb6`；其中 server.js 与本次源码逐字节相同。未据此声称正式站当前后端一定是同 HEAD。正式站若返回不同协议或状态，应停止并记录差异，不临时猜接口。
