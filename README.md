# ThingsPanel 乐橙云接入

将中国乐橙云开发者账号下的设备通道接入 ThingsPanel，按需查询 HTTPS HLS 播放地址，并通过消息通道接收安防与消防告警。插件不代理媒体、不保存视频，不提供云台和录像回放。

## 使用条件

- 中国乐橙开放平台应用的 App ID / App Secret，以及已加入该开发者账号的设备。
- 视频设备使用 H.264 视频和 AAC 音频；云直播需要相应的权限、流量和套餐。
- 消息通道需向乐橙申请开通。每个云应用只使用一个消费组和一个插件副本，绑定此应用中所有需要处理的告警通道。未知类型或未绑定消息会暂停整批确认，需补齐绑定或扩展明确的字段映射。
- ThingsPanel 提供托管插件身份、租户接入点与设备绑定，以及设备 MQTT 凭据。插件 HTTP 端口仅对受信平台后端开放；终端请求须由后端先检查租户与设备权限。
- 告警启用时，必须把持久目录挂载到 `/state`，所有者为 UID/GID `65534:65534`。生产使用单副本，不能让其他服务同时消费相同 app/group。自动安装所用 Agent 必须支持并实际挂载签名目录的 `volumes`；请核对容器 `/state` 的可写持久卷，健康检查本身不能证明告警状态可保存。

## 配置顺序

1. 安装插件后，在租户接入点填写 `app_id`、`app_secret`，选择主码流 `0` 或辅码流 `1`。
2. 发现设备，逐通道绑定到平台设备。设备配置保存 `device_serial` 和 `channel_no`，不保存播放地址。
3. 通过受信平台后端即时调用插件的播放查询接口，取得 `imou_play_url_hls` 后交给支持 HLS 的播放器。首次查询可能在乐橙端创建直播资源；不会更改直播计划，也不会删除已有直播。
4. 如需告警，先开通消息通道，再开启 `alarm_enabled`，选择 `group1`、`group2` 或 `group3`。插件以 5 秒间隔调度消息处理，网络延迟或重试会延长实际间隔，成功收到 MQTT broker 的 QoS 1 确认并写入去重摘要后才提交整批消费位点。

播放查询沿用萤石的 `query/stream_url` 语义，通过即时 HTTP 回调返回。插件没有把敏感地址加入设备属性或历史遥测，也不通过可能被平台持久化的 MQTT 命令回执发送地址。

```http
POST /api/v1/device/command
Content-Type: application/json

{"device_id":"PLATFORM_DEVICE_ID","command":{"method":"query","params":{"key":"stream_url"}}}
```

响应的 `message` 是 JSON 字符串，包含 `imou_play_url_hls`、`imou_device_serial`、`imou_channel_no` 和 `source=imou`。`imou_stream_expire_at` 为空，表示官方响应未给出过期时间；它不代表永久有效。响应使用 `Cache-Control: no-store`。调用方也应关闭响应体日志、缓存和数据库存储，不把直播 URL 当作普通遥测字段。

`query/state` 返回已绑定的设备和通道身份，不请求视频。插件拒绝未绑定设备以及播放查询期间发生解绑或配置变化的请求。

## 告警字段

| 字段 | 含义 |
| --- | --- |
| `imou_alarm` | 告警标志，布尔值 |
| `imou_alarm_id` | 官方告警 ID；缺失时使用消息 ID |
| `imou_alarm_name` | 官方事件类型码 |
| `imou_alarm_time` | 事件发生时间，UTC RFC3339 |
| `imou_device_serial` / `imou_channel_no` | 上游设备序列号与原始通道编号 |
| `imou_observed_at` | 插件处理时间，UTC RFC3339 |

字段含义对齐萤石，前缀使用 `imou_`。敏感图片 URL、访问令牌和直播签名 URL 不上报。消息消费是至少一次交付，broker 确认不等于平台数据库写入成功；网络中断或进程崩溃的极小窗口仍可重复，平台可用告警 ID 做幂等处理。消息在乐橙通道保留两天，位点重置会记录警告。去重摘要达到每组 100000 条时停止消费，需在确认历史交付后制定归档迁移策略，不能直接删除活跃状态文件。

## 离线镜像安装

从 [0.1.1 Release](https://github.com/ThingsPanel/thingspanel-device-connector-imou/releases/tag/v0.1.1) 下载目标架构的镜像归档及 SHA256SUMS，核验后 `docker load` 导入。签名目录使用目标主机 `docker image inspect` 实际返回的镜像 ID。OCI索引、平台manifest、config digest以及不同Docker存储引擎的inspect ID不能混用；Release的image-identities.json可核对对应关系。

公开离线包不要求安装主机具备私有GHCR读取权限。Agent本身不主动拉取插件镜像。告警自动安装须支持签名目录持久卷并实际挂载；没有此能力时应由受控手动部署提供专属/state，不能把健康启动视为告警存储就绪。

## 部署与开发

运行环境变量：

| 变量 | 用途 |
| --- | --- |
| `CONNECTOR_SERVICE_IDENTIFIER=imou` | 平台服务标识 |
| `CONNECTOR_INSTANCE_ID` | 安装实例 ID |
| `THINGSPANEL_BACKEND_URL` | 内网平台后端地址 |
| `TP_PLUGIN_RUNTIME_TOKEN_FILE` 或 `TP_PLUGIN_RUNTIME_TOKEN` | Agent 注入的托管身份 |
| `TP_MQTT_BROKER` | 设备遥测 MQTT broker |
| `IMOU_STATE_DIR=/state` | 告警摘要及同组锁的持久目录 |
| `CONNECTOR_LISTEN_ADDR=:9001` | 内网 HTTP 地址 |
| `SERVICE_SYNC_INTERVAL=60s` | 绑定对账间隔，最小 5 秒 |

凭据在安装后的租户接入点中填写，不打进镜像。建议容器以非 root、只读根文件系统、`cap-drop=ALL`、`no-new-privileges` 运行，仅 `/state` 可写；HTTP 端口只在平台内部网络可达。

```sh
go test -race ./...
go vet ./...
go build .
docker build -t imou:0.1.1 .
```

[官方接口与字段依据](docs/api-contract.md) · [消息消费设计](docs/events.md) · [许可证据](docs/license-evidence.md) · [部署与发布材料](docs/install-and-publish.md)

原创部分采用 MIT；依赖保留各自许可证与义务，见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) 及 `licenses/`。
