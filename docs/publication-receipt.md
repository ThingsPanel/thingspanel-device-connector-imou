# 正式资源中心投稿回执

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


## 0.1.1 正常修订材料

0.1.0旧回执及其原始image/manifest保持不变。后续已取得SDK明确追溯授权，并补齐镜像许可、UID65534状态目录和正式Agent允许的运行元数据，形成独立0.1.1-agent制品：`ghcr.io/thingspanel/thingspanel-device-connector-imou@sha256:a31719036995198807e5a33862ecfb95a890b03ad72c7587e9acfbaf58eeaaf4`。

新版请求位于本地 `.local/followup/release/submission-0.1.1.json`，本地schema预检通过；该文件不包含账号、运行身份或厂商凭据。当前没有0.1.1投稿回执，旧0.1.0仍pending时不能新投。请独立审核方正常退回旧回执，备注“修订SDK许可随包材料、运行UID及安装器兼容元数据”；投稿者读回rejected并确认无其他pending/approved后，再用submit_plugin提交新版本，保留旧回执历史。若已approved则按更高版本更新流程处理，不能原位改旧镜像。

详见 [正常修订流程与源码依据](pending-submission-update.md)。本轮没有调用任何审批/驳回或管理员绕过接口。真实乐橙账号和硬件仍未验收；当前正式Agent的告警持久卷能力仍是独立限制。
