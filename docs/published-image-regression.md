# 最终制品签名安装与生产入口回归

最终 Agent 兼容制品已通过独立签名启动、真实社区平台托管身份对账及完整 TLS 模拟云回归。**正式 Agent 仍不提供 `/state` 持久卷，因此不能宣称告警持久化已通过正式自动安装验收。** 使用独立命名卷直接运行同一镜像时，告警确认重试、重启去重、MQTT 和平台 API 读回均通过。

## 精确制品

| 项目 | 已验证值 |
| --- | --- |
| 源码 | `2e1a56843788910309c6265f2265f5448b6021f9` |
| CI | `52419369952` |
| OCI index | `sha256:a31719036995198807e5a33862ecfb95a890b03ad72c7587e9acfbaf58eeaaf4` |
| arm64 manifest | `sha256:1d90e8d4b136813119b583bad2a1642b2c58c1bcaedc5011492b7bb617ca8c27` |
| arm64 image config / 本机经典 Docker image ID | `sha256:8fb96bde4fad6300cb849fe608f3481c6d5fd6651b793f84f11c697d8dcf699c` |
| 正式 Agent | `plugin-connectors-v1.0.11`，arm64 SHA256 `99882cf93a7d7e090ee0d76aa637538bc1a2d9590a690adae927149b63329c64` |

完整 index → manifest → config → layers → 本机 RootFS.diff_ids 证据为 `.local/followup/release/final-published-chain-proof.json`。不同 Docker image store 的 `.Id` 可能显示 manifest digest 或 config digest，核对时必须按完整 OCI 链区分。

## 实测结果

平台为专属社区 v1.4.9 实例 `imou-qa-01a2bf13`；复用 PostgreSQL、Redis、broker-owner、Mosquitto、backend 和 Encore 六服务。未新建第二套平台，未操作其他项目实例或共享签名目录。

| 验证项 | 结果与边界 |
| --- | --- |
| 临时签名目录 | 全新独立 Agent state、临时 P-256 密钥、临时 public trust root、仅含 imou 的 catalog；正式 Agent 自行验签，未写正式信任根 |
| 镜像安装 | prepare、grant、activate 成功；镜像 Config.Labels 为空，默认入口 `/app/connector`、User=`65534:65534`、只读 rootfs |
| 运行身份与对账 | Agent instance、CONNECTOR_INSTANCE_ID、实际平台签发 plugin_instance 均为 `imou`；真实平台 API 签发身份，生产入口恢复关闭告警的合成测试绑定，health=ok |
| Agent 卷负边界 | catalog 声明 `/state` rw 卷，但正式 Agent 实际 `Mounts=[]`；真实写入探针报 `Read-only file system`。不能用新版开发 Agent 的能力冒充正式支持 |
| 正常 TLS 与官方域名 | 原生产域名 `openapi.lechange.cn` 保持不变，普通 DNS 解析先核实指向隔离 mock IP；仅测试容器挂测试 CA，并用 SSL_CERT_FILE 正常校验证书与主机名；mock 核对 TLS SNI 和请求签名 |
| 凭证刷新与发现 | 真实平台发现请求进入生产 HTTPS 客户端；mock 一次返回 TK1002，客户端刷新并重试成功，发现合成通道 |
| 按需 HLS | 首次查询不存在后创建，再查询 HTTPS 地址；第二次即时查询仍访问云 API；响应 no-store，地址不写遥测或状态文件 |
| 实际绑定与遥测 | 平台正式 batch API 创建绑定和 MQTT voucher；发布镜像经真实 MQTT QoS1 上报，平台遥测 API 实际读回七个 imou 字段 |
| 手动确认与重试 | pullMessages 发送 JSON 布尔 autoCommit=false；第一次 commitOffset 注入 MC1001，之后重试成功；未提前确认丢弃消息 |
| 重启持久去重 | 直接容器使用新独立 `/state` 命名卷；重启后 mock 实际重放同一 msgId，平台所有值和 ts 均保持不变，卷内存在该 msgId 的 SHA256 去重 key |
| 解绑 | 平台实际删除测试设备后，生产入口拒绝查询。SDK v1.1.0 将 handler 错误映射为 HTTP 500，实际日志确认为 `device is not bound`，不将其误判为仍可查询 |

最终 mock 计数：accessToken=3、deviceList=2、forced_TK1002=1、getLiveStreamInfo=3、bindDeviceLive=1、pullMessages=2、commitOffset=3、forced_commit_failure=1；签名/SNI 和 autoCommit 类型无错误。

Agent 初次 activate 因本机 Docker 慢启动超过确认窗口返回 unresolved，但容器已运行。按同一 request_key 正常重放 activate 后，Agent 仅重新 inspect 并确认 started=true，没有盲目二次 start、手改账本或绕过校验；原响应与恢复响应均保留。

## 生产入口与模拟边界

回归直接使用上述不可变镜像 ID，未重编插件、未换入口、未使用源码 fakeCloud 驱动。仅两个测试容器：TLS mock 和正式插件。mock 使用独立 internal network；生产容器以 extra_hosts 定向官方域名，测试 CA 只读挂载仅限本容器；不使用 InsecureSkipVerify，不改全局信任，不改生产代码。

`mock.go` 独立提供合成 accessToken、deviceList、getLiveStreamInfo/bindDeviceLive、pullMessages、commitOffset 及无秘密计数。合成账号、设备、告警和不可实际播放的 HLS 地址只用于协议与平台链路验证。**真实乐橙账号、消息通道权限、实际接口线上契约、真实摄像头及播放可用性仍未验证。** 消息方法页证据缺口另见 `api-contract.md`。

直接运行时由测试脚本挂载命名卷，用于证明插件在卷可用时的正常行为，不能称为旧正式 Agent 成功提供了持久卷。正式自动安装仍须由安装器维护方提供持久状态能力。

## 本地复现与证据

完整本地目录：`/Volumes/KIOXIA/code/thingspanel-device-connector-imou/.local/followup/production-regression/`。

- `round-final-agent/public-evidence.json`：可公开的无秘密结论与计数。
- `final-agent-compatible/final-evidence.json`：最终签名安装、托管身份、健康及卷负边界；同目录保存 prepare/grant/activate、幂等恢复及正常 retire 回执。
- `round-final-agent/`：最终容器配置、平台读回、去重账本证据。
- `api_helpers.py`、`final_agent_setup.py`、`finish_agent.py`：实际平台身份签发与正式 Agent 控制流程。
- `create_test_ca.py`、`mock.go`、`start_regression.py`、`run_regression.py`：私有测试 CA、TLS mock、生产镜像 DNS/目录前置检查及完整动态回归。
- `finish_final_round.py`：删除本次测试设备，归档无秘密证据，清理两台回归容器并暂停独立 Agent；保留专属卷与证据。

已有测试身份和 Agent generation 不可直接重复初始化。复现前检查本地状态，使用新的 Agent state 目录与新的命名卷；签名对账阶段还需恢复专属的关闭告警基线设备。无需真实云账号，告警启用前必须先通过 DNS 与目录前置检查。构建 mock 的命令为：

```sh
cd /Volumes/KIOXIA/code/thingspanel-device-connector-imou/.local/followup/production-regression
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o mock-openapi mock.go
IMOU_QA_IMAGE_ID=sha256:8fb96bde4fad6300cb849fe608f3481c6d5fd6651b793f84f11c697d8dcf699c \
IMOU_QA_STATE_VOLUME=<new-dedicated-volume> python3 start_regression.py
IMOU_QA_IMAGE_ID=sha256:8fb96bde4fad6300cb849fe608f3481c6d5fd6651b793f84f11c697d8dcf699c \
python3 run_regression.py
```

真实账号、运行 token、临时签名私钥和 CA 私钥只留本地私有文件，不提交 Git。首轮 config `70725e…` 的结果保留于 `round-70725`；其 Config.Labels 导致正式 Agent prepare 拒绝的历史结果保留于 `final-agent`。最终使用新制品完成正向测试，没有修改旧镜像冒充同 digest。
