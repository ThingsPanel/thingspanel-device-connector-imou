# 验收结果

记录日期为 2026-12-29。测试结果与已知阻塞如下。没有把模拟结果表述为真实乐橙设备、云端或 ThingsPanel 安装验收。

## 已完成

| 检查项 | 结果 | 证据 |
| --- | --- | --- |
| Go race 测试 | 通过 | `go test -race ./...`，日志见 `.local/qa/logs/go-test-race.log` |
| Go vet | 通过 | `go vet ./...`，无诊断，日志见 `.local/qa/logs/go-vet.log` |
| Linux amd64 构建 | 通过 | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build`，产物和 SHA-256 在 `.local/qa/bin/` |
| Linux arm64 构建 | 通过 | `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build`，产物和 SHA-256 在 `.local/qa/bin/` |
| 本机 MQTT 告警消费 | 通过 | 主代理在独立本机 Mosquitto 上完成 QoS 1 投递、失败不提交消费位置、pending 同批重试、重建消费者并读回磁盘状态后的去重和解绑不提交。记录在 `.local/root-mqtt/test-result.log`。这是合成云消息与本机 broker 测试，不代表真实云或平台读回。 |
| 同类许可核验 | 通过 | GitHub License API 显示 `Imou-OpenPlatform/Imou-Home-Assistant` 和 `user2684/imouapi` 均为 MIT，见 `docs/license-evidence.md` |
| SDK 固定版本许可比对 | 未获公开许可结论 | 当前 GitHub main 为 Apache-2.0，但 v1.1.0 tag 没有许可文件，且构建源码哈希与 main 不完全相同。本任务用户授权仅作为本插件内部私有依赖和镜像的依据，仓库和镜像维持私有。哈希证据在 `.local/license-evidence/sdk-main/`。 |

## 未执行或受阻

| 检查项 | 状态 | 原因与影响 |
| --- | --- | --- |
| 本机 Docker 镜像构建和容器启动 | 未执行 | 构建命令时 Docker Engine socket `unix:///Users/junhong/.orbstack/run/docker.sock` 不可连接；随后只读检查发现 OrbStack、Docker Desktop 和 default context 均不可连接。未创建本次测试容器、网络或卷。 |
| 独立 community Compose 平台副本 | 未执行 | 现有可复用 v1.4.9 社区组装材料为 `/Volumes/KIOXIA/code/tp-batch1/release/official-v149-smoke/install/docker-compose.yml`。因 Docker Engine 不可用，未复制或启动新的 `imou-qa` 平台，现有 CE 实例、卷和签名目录未被修改。 |
| ThingsPanel 插件安装与平台读回 | 未执行 | 需要新建隔离 CE 平台并运行安装器。当前没有新的平台安装、绑定、设备/告警读回证据。 |
| 真实 Imou 账户或设备 | 未执行 | 本轮没有使用真实云账户或实体设备。 |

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

Docker daemon 断开后曾短暂尝试打开 OrbStack 应用以诊断连接。按主代理要求，随后停止等待，没有更改 Docker context、创建容器/卷或重启共享服务。现有服务和签名材料均未作为本轮写入目标。
