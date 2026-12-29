# 最终独立 Agent 签名安装验收

最终 Agent 兼容制品已通过正式 Agent `plugin-connectors-v1.0.11` 的签名校验、prepare、grant、activate、生产入口健康检查和真实平台托管身份启动对账。**告警持久化的正式自动安装仍被 Agent 缺少 `/state` 卷支持阻塞**；不能把直接容器挂卷的成功结果当成正式 Agent 已支持持久卷。

## 最终结果（0.1.1，config 8fb96…）

- 不可变镜像 config / 本机经典 Docker image ID：`sha256:8fb96bde4fad6300cb849fe608f3481c6d5fd6651b793f84f11c697d8dcf699c`。
- OCI index：`sha256:a31719036995198807e5a33862ecfb95a890b03ad72c7587e9acfbaf58eeaaf4`；完整制品链见 `.local/followup/release/final-published-chain-proof.json`。
- 正式下载 Agent arm64 SHA256：`99882cf93a7d7e090ee0d76aa637538bc1a2d9590a690adae927149b63329c64`；独立全新 state、临时 P-256 签名密钥和仅含 imou 的 catalog，不写共享签名目录或正式信任根。
- Agent instance、CONNECTOR_INSTANCE_ID、实际平台签发 plugin_instance 全部统一 `imou`。独立 Agent generation=1；平台按已有记录正常签发下一代 generation=2，未伪造 token。
- 镜像 Config.Labels 为空，正式 Agent 的 prepare/grant 成功；默认 `/app/connector` 入口，User=`65534:65534`，只读 rootfs。实际平台绑定恢复与 health=ok 均通过。
- 首次 activate 因 Docker 慢启动超过确认窗口返回 409 unresolved；容器已运行后，以相同 request_key 正常重放 activate 返回 200/started=true。Agent 仅 inspect 确认既有启动，没有二次 start、手改账本或绕过校验；原始 409 和恢复 200 都保留。
- 正式 Agent 忽略 catalog 中的 volumes，真实 Docker inspect `Mounts=[]`；实际 `/state` 写入报 `Read-only file system`。这是负向检查的预期失败，不能写成持久化安装成功。
- 验收后通过 Agent 自身 revoke → accept 下一代 → retire 正常清退受管插件；独立 Agent 已暂停，所有状态和证据保留。

最终签名安装证据：`.local/followup/production-regression/final-agent-compatible/final-evidence.json`。可公开的无秘密合并结论：`.local/followup/production-regression/round-final-agent/public-evidence.json`。

同一发布镜像随后以独立命名卷和仅限测试容器的 TLS CA/DNS 配置运行，已通过生产客户端的 TK1002 刷新、按需 HLS、真实 MQTT/平台 API 读回、autoCommit=false、确认失败重试、重启持久去重及解绑后拒绝查询。最终 mock 计数为 accessToken=3、deviceList=2、getLiveStreamInfo=3、bindDeviceLive=1、pullMessages=2、commitOffset=3，forced_TK1002=1、forced_commit_failure=1。解绑后的真实 HTTP 返回为 500，日志确认为 `device is not bound`；SDK v1.1.0 将 handler 错误映射为 500，该请求被拒绝，不是 HTTP 成功。完整方法与边界见 `published-image-regression.md`。

测试云数据均为合成，真实乐橙账号、消息通道权限、实际线上方法契约、摄像头及播放仍未验收。旧本地镜像、旧命名基线和首次带标签制品的记录只保留作历史，不代替上述最终制品结果。

---

# 历史基线记录

本记录仅覆盖本地隔离安装条件，不构成正式资源中心审核或真实乐橙设备验收。

## 当前已证实的边界

实际现用官方 Agent 二进制来自已有安装实例的只读 Mounts 定位：`/Volumes/KIOXIA/code/tp819-lab-v1410/official-signed-v104-template-pilot/tp-agent-linux-arm64`，SHA256 `99882cf93a7d7e090ee0d76aa637538bc1a2d9590a690adae927149b63329c64`。复制到本仓 `.local/followup/agent`，未修改原件或既有实例。Agent 基底使用本机官方 `registry.cn-hangzhou.aliyuncs.com/thingspanel/thingspanel-go:v1.4.9`，config ID `sha256:ee4a546a3a0c313c77442432025ab99de3d0c19c98a1ac1b12627a3ff2141081`、registry digest `sha256:eb1409e8804845420f634a74c314ffc6debd580e52c19d4e6ce8cb8d8e7b0281`。控制面为新建 `imou-signed-qa-agent`，私有 Unix socket `/ctl/agent.sock` + 随机控制 token。

独立生成临时 P-256 ECDSA 密钥与 public trust root，对仅含 imou 的临时 catalog 原始字节计算 SHA256 后签 ASN.1 签名。私钥、token、运行身份只保存在 `.local/followup/agent`，不进入 Git。未写共享签名目录或正式信任根。

| 检查 | 结果 |
| --- | --- |
| Agent 目录校验 | 正确签名 `/v1/catalog` 200；修改 catalog 一个换行但不重签后 400，恢复原字节后继续正常 |
| 旧版镜像基线 | 使用先前本地构建 `imou-local:0.1.0`，config ID `sha256:69f1537541aaa43a844d1f2c2f81b712da57b9d0574493e5c8c6b3bb6aff0016`；这不是从私有 GHCR 拉下的正式发布镜像 |
| Agent 安装 | `/v1/accept-generation`、`/v1/prepare`、`/v1/grant`、`/v1/activate` 返回 200。现用 Agent 是 singleton 契约，instance 必须等于 catalog ID `imou` |
| 容器实际限制 | 生产入口 `/app/connector`，User=`65534:65534`，ReadonlyRootfs=true，CapDrop=ALL，网络为独立社区验收项目网络 |
| 生产入口健康 | 从实际平台 backend 容器请求 `http://imou-signed-qa:9001/health`，返回 status=ok / serviceIdentifier=imou |
| 托管身份启动对账 | 通过实际平台 API 创建关闭告警的合成接入点与设备，重启生产容器后 state 查询恢复设备标识；没有调用乐橙云。旧基线的 Agent instance、SDK instance 与平台 plugin_instance 测试命名不同，此项只证明服务范围托管接口可用，不证明 instance 严格一致；最终版本统一 imou 后须复验 |
| 持久卷阻塞 | catalog 已声明 `/state` rw 命名卷，但现用正式 Agent 二进制忽略该字段，Docker inspect 实际 `Mounts=[]`。容器执行 `touch /state/imou-agent-write-probe` 明确失败：Read-only file system |

**现用正式 Agent 不能完成告警持久化安装验收。** 新版源码中的 volumes 能力不能作为该正式二进制已支持的证据。即使镜像 `/state` owner 对齐 65534，缺少命名卷仍然使只读根目录不可写；禁止用临时目录或 token 目录替代持久化。本轮未修改安装器等外部仓库。

## 复现材料与接口

本地完整材料：`/Volumes/KIOXIA/code/thingspanel-device-connector-imou/.local/followup/agent/`。

- `prepare_agent.py`：从指定本地 image ID 生成临时单插件 catalog 与临时签名；可用 `IMOU_QA_IMAGE` 指向最终已加载的制品。运行前检查现有 Agent 状态，不能覆盖正在验收的同代 profile。
- `start_agent.py`：仅启动本次独立 Agent，私有 run/state/catalog/trustroot，挂载 Docker socket；不启动第二套平台、不操作其他组 Agent。
- `client.go` / `agent-client`：仅用于私有 Unix socket 请求，不在生产插件增加 endpoint。
- `issue_identity.py`：调用实际社区平台 `/api/v1/plugin/runtime/identity` 签发租户范围身份，不伪造 token；generation 与 instance 必须结合现有状态调整，不能重复发 generation=1。
- `check_signature.py`：校验目录篡改拒绝，并在 finally 恢复原 catalog 字节。
- `prepared-readback.json`、`prepare-bare-response.json`、`activate-response.json`、`state-write-probe.txt`、`health.json`：对应实际结果，均无身份 token。
- `baseline_platform.py`：关闭告警的合成接入点，通过实际平台 API 绑定后重启生产入口，验证托管身份启动对账；无需乐橙云调用。

最小流程：签目录 → Agent init/start → 实际平台签发身份 → Agent accept-generation → prepare（profile=imou，identity_token 一次性传入）→ grant → activate → 实际 Docker inspect 与 health。prepare、grant、activate 必须使用同一 request_key。只读根目录与实际 /state 写入探针均不可跳过。

先前 `.local/platform/driver` fakeCloud 模拟驱动没有用于本次 Agent 安装。这里启动的是本地镜像真实生产入口；真实云 API 与真实摄像头仍未验证。最终合规镜像及正式 Agent 若有更新，须追加固定 digest/config ID 与实际重新验收结果，不能覆盖此旧版失败证据。
