# 验收结果

记录日期为 2026-12-29。测试结果与已知阻塞如下。没有把模拟结果表述为真实乐橙设备、云端或 ThingsPanel 安装验收。

## 已完成

| 检查项 | 结果 | 证据 |
| --- | --- | --- |
| Go race 测试 | 通过 | `go test -race ./...`，日志见 `.local/qa/logs/go-test-race.log` |
| Go vet | 通过 | `go vet ./...`，无诊断，日志见 `.local/qa/logs/go-vet.log` |
| Linux amd64 构建 | 通过 | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build`，产物和 SHA-256 在 `.local/qa/bin/` |
| Linux arm64 构建 | 通过 | `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build`，产物和 SHA-256 在 `.local/qa/bin/` |
| 本机 MQTT 告警消费 | 通过 | 独立本机 Mosquitto 上完成 QoS 1 投递、失败不提交消费位置、pending 同批重试、重建消费者并读回磁盘状态后的去重和解绑不提交。记录在 `.local/root-mqtt/test-result.log`。这是合成云消息与本机 broker 测试，不代表真实云或平台读回。 |
| 同类许可核验 | 通过 | GitHub License API 显示 `Imou-OpenPlatform/Imou-Home-Assistant` 和 `user2684/imouapi` 均为 MIT，见 `docs/license-evidence.md` |
| SDK 固定版本许可比对 | 未获公开许可结论 | 当前 GitHub main 为 Apache-2.0，但 v1.1.0 tag 没有许可文件，且构建源码哈希与 main 不完全相同。本任务用户授权仅作为本插件内部私有依赖和镜像的依据，仓库和镜像维持私有。哈希证据在 `.local/license-evidence/sdk-main/`。 |

## 容器与平台最终验收

本地 Docker 初次构建时不可连接，随后恢复。最终结论如下：

| 检查项 | 状态 | 证据与边界 |
| --- | --- | --- |
| 双架构私有镜像 | 通过 | CI 52414611898，amd64/arm64，固定 OCI 索引见 `device-connector.yaml`；包已读回 private，附 SBOM 和来源证明 |
| 发布镜像容器 | 通过 | CI 实际拉取已发布镜像，UID10001、只读根文件系统、健康检查及重启后健康检查通过 |
| 本地镜像构建 | 通过 | 同功能源码构建 imou-local:0.1.0，linux/arm64；日志 `.local/release/local-image-build.log` |
| 独立社区平台 | 通过 | 新建 `imou-qa-01a2bf13` 项目，实际正式 API 注册、身份签发、接入点、发现及绑定通过 |
| 平台 MQTT 读回 | 通过 | 真实 broker/后端 API 读回合成告警；重启去重、解绑通知和即时播放地址禁缓存通过，详见 [平台验收](platform-acceptance.md) |
| Agent 签名安装 | 未执行 | 没有修改共享签名目录；平台验收使用正式服务注册及绑定 API，未冒充 Agent 签名安装成功 |
| 真实 Imou 账号与设备 | 未执行 | 云侧为独立合成驱动，不代表乐橙消息通道、真实 HLS 解码或实机验证 |

平台验收驱动只在 `.local/platform/driver` 的源码副本中注入 fakeCloud，容器挂载该驱动执行；发布镜像的生产入口只做 CI 启动与健康/重启验证，两类证据不能合并为“发布镜像真实云通过”。当前 v1.1.0 SDK 的公开再分发许可仍缺明确依据；镜像和源码保持私有。正式资源中心已受理 imou 0.1.0，回执 `1e00f73b-7235-4a82-befc-ac21a19a5ce1`，状态 pending；已声明私有交付与 SDK 授权范围，未自审，不能报告已上架。

## 可复用社区镜像

上述 v1.4.9 Compose 组装声明的核心镜像如下，供独立环境恢复后使用：

- `registry.cn-hangzhou.aliyuncs.com/thingspanel/thingspanel-vue:v1.4.9`
- `registry.cn-hangzhou.aliyuncs.com/thingspanel/thingspanel-go:v1.4.9`
- `registry.cn-hangzhou.aliyuncs.com/thingspanel/thingspanel-encore:v1.4.9`
- `registry.cn-hangzhou.aliyuncs.com/thingspanel/thingspanel-mosquitto:v1.4.9`
- `registry.cn-hangzhou.aliyuncs.com/thingspanel/redis:6.2.7`
- `registry.cn-hangzhou.aliyuncs.com/thingspanel/timescaledb:14`
- `registry.cn-hangzhou.aliyuncs.com/thingspanel/thingsvis-server:v1.0.23`
- `registry.cn-hangzhou.aliyuncs.com/thingspanel/thingsvis-studio:v1.0.23`
- `tdengine/tdengine:3.3.6.0`

恢复 Docker Engine 后，隔离验收应使用新的 Compose project 名、网络、命名卷和本机回环端口，使用该 project 专属的凭据与持久状态，不复用现有实例的硬件身份、许可证、签名目录或数据卷。

## 操作说明

Docker daemon 断开后曾短暂尝试打开 OrbStack 应用诊断；后来 daemon 恢复可连接后才新建专属验收项目。没有更改全局 Docker context，既有平台容器、数据卷和共享签名材料未作为本轮写入目标。专属验收数据卷与私有证据保留，验收完成后停止该项目容器。
