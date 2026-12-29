# 正式资源中心投稿回执

## 0.1.1 修订投稿

2026-12-29T01:16:03Z，沿用原投稿账号正常提交 `imou@0.1.1`，状态 **pending（待审）**，未执行审核或审批。

- 新回执：`dd570c9f-5688-4a8f-a8b0-96c4fdca91a6`。
- 类别：`device`；架构：`amd64`、`arm64`。
- 不可变镜像：`ghcr.io/thingspanel/thingspanel-device-connector-imou@sha256:a31719036995198807e5a33862ecfb95a890b03ad72c7587e9acfbaf58eeaaf4`。
- 公开指南：https://r.thingspanel.cn/guides/imou-0.1.1.html （HTTP200，正文已核对）。
- 公开双架构离线制品与许可材料：[Release v0.1.1](https://github.com/ThingsPanel/thingspanel-device-connector-imou/releases/tag/v0.1.1)。源码已公开；SDK v1.1.0 的追溯 Apache-2.0 LICENSE 及 LICENSE_SCOPE.md 随镜像和 Release 分发。
- 实际请求 SHA256：`acc5ad5f2d5d008fffc97fca4d7e21e7cb3bbb2a3a55c19e0eb56ace7f5eeeb4`；发布前 schema PASS，浏览器发送前同字节摘要一致。

前置读回旧回执 `1e00f73b-7235-4a82-befc-ac21a19a5ce1` 为 **rejected**，审核时间 `2026-12-29T01:13:27.643898Z`；新版0.1.1查询为404。随后正常 POST `/api/market/plugins` 返回HTTP200/code0/pending，再 GET `/api/market/plugins/imou/versions/0.1.1` 返回HTTP200/code0；传入字段逐项一致，发布者与旧回执相同。审批页面待审列表显示新版一条记录。没有修改旧manifest、覆盖旧制品、重复投稿或自行审批。

公开介绍、更新说明与FAQ采用已核实使用资料，不含内部模拟、测试或审核过程；保留 UID/GID65534 可写专属状态目录和支持 signed catalog volumes 的 Agent 前置条件。当前正式 Agent v1.0.11 的状态卷能力仍有限制，真实乐橙账号/设备仍未实测，不能据待审回执声称全量安装或实机验收完成。

完整请求、预检与脱敏回执在 `.local/followup/release/resubmit-0.1.1/`；登录令牌未写入文件或日志。签名安装和回归证据见 [安装记录](signed-install-acceptance.md)、[发布镜像回归](published-image-regression.md)。正常状态处理依据见 [修订流程](pending-submission-update.md)。

---

# 0.1.0 初次投稿历史

2026-12-29 通过已授权的既有登录会话提交，仅进入独立待审流程，没有执行审批。未创建新凭据，未把会话令牌写入仓库、参数文件或日志。

- 插件：`imou`，版本 `0.1.0`，用途为安防消防，API 分类 `device`。
- 回执 ID：`1e00f73b-7235-4a82-befc-ac21a19a5ce1`。
- 状态：`pending`（待审），不是已上架。
- 源码仓库：https://github.com/ThingsPanel/thingspanel-device-connector-imou ，PRIVATE。
- 固定镜像：`ghcr.io/thingspanel/thingspanel-device-connector-imou@sha256:6bc35264e7871d5e6f824226c0bb682950752bc1cf721db55a8cb7b68a6355c9`，包 visibility=private，linux/amd64、linux/arm64。
- 许可字段：`MIT (connector); SDK v1.1.0 internal authorization only`。使用条件明确声明私有镜像拉取权限和 SDK 对应使用/再分发授权，不能据此向公众分发固定 SDK 衍生制品。
- 请求 JSON SHA-256：`e4f565a5aa58c2262de9c07236ef2461bc87779648da400fa9761c8a80053ce1`；Publisher1.5.0 schema 本地预检通过，浏览器发送前用 Web Crypto 计算的摘要相同。

核重 GET `/api/market/plugins/imou/versions/0.1.0` 使用既有身份返回404；POST `/api/market/plugins` 返回 HTTP200/code0/pending；再 GET 同版本返回 HTTP200/code0，所有传入字段逐项比较无差异。正式审批页面在待审状态下按 imou 检索显示一条乐橙云接入 0.1.0 记录。没有更换版本重投或调用审核接口。

安装清单及源码文档后续记录提交与镜像构建快照分开：镜像功能源码为 `7116da43cdb5cef3c7d6157a425f01f769cded79`，CI为 [52414611898](https://github.com/ThingsPanel/thingspanel-device-connector-imou/actions/runs/52414611898)。设备通道绑定、真实本地平台MQTT/API读回和重启去重使用独立合成云驱动验收；真实乐橙账号、消息通道权限和实际视频解码没有实测。签名 Agent 安装目录未修改。

行业声明使用现有 API 能接受的公开用途资料。当前插件投稿 schema 仅有 `category`，没有行业字段；门户行业筛选使用维护方的目录映射。安防消防筛选中的具体展示需资源中心维护方在审核/上架时核对，不能将本次 device 投稿说成已验证该公开筛选页。

完整请求、脱敏回执及镜像证据保留 `.local/release/`；私有登录、MQTT voucher 和真实测试账号文件均没有提交。
