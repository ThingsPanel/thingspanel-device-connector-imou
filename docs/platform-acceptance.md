# 独立社区平台验收

日期：2026-12-29。平台为官方社区 v1.4.9 镜像；所有实例均位于 `.local/platform`，Compose project `imou-qa-01a2bf13`。新建 PostgreSQL、Redis、broker-owner、Mosquitto、backend、Encore、connector，使用独立项目网络与命名卷，宿主端口全部随机绑定 127.0.0.1。未复用旧数据库、许可证、硬件身份或共享签名目录。

## 验证边界

**实际验证了平台 API、运行身份、设备绑定、MQTT、平台遥测读回、通知解绑和重启恢复；乐橙云部分为合成模拟。** 未提供真实乐橙账号或摄像头，因此不代表真实云接口、消息通道权限、云播放套餐或视频解码验收。

验收驱动位于 `.local/platform/driver`。它复制当前插件 Go 源码，保留 handler、严格对账、EventConsumer、MQTT 与 SDK；替换 main 为本地专用 syntheticCloud 注入。该驱动返回单个合成摄像头、不可实际播放的 synthetic.invalid HLS 地址及一条合成告警，不改变生产客户端固定官方域名，也不增加生产测试 endpoint。容器以 `imou-local:0.1.0` 为基底、挂载并执行本地驱动 binary，而非发布镜像的 `/app/connector` 入口。因此不能把此结果称为发布镜像的真实乐橙云验收。生产镜像容器启动另由 CI 检查。

## 通过结果

| 项目 | 实际结果 |
| --- | --- |
| 新测试账号 | 隔离数据库内生成随机密码，平台真实登录成功；秘密仅留 `.local/platform/*.private.json` 与私有本地配置 |
| 插件注册 | POST `/api/v1/service` 注册 imou，service_type=2；service_config.http_address 使用 `connector:9001`，平台自行添加 http scheme |
| 运行身份 | POST `/api/v1/plugin/runtime/identity` 实际签发租户范围 token，插件用它读取绑定并心跳；未伪造 JWT |
| 接入点与发现 | 平台 API 创建接入点、通过 SDK HTTP 路由调用模拟云发现；返回一台合成摄像头的独立通道 |
| 绑定 | POST `/api/v1/device/service/access/batch` 生成真实平台设备及设备 MQTT voucher，插件收到绑定并按启动对账恢复 |
| 设备模型 | 读回 access_way=B、activate_flag=active，device_type 空，未创建网关或子设备；插件清单使用 direct 与单通道独立绑定一致 |
| 告警 | 插件将 synthetic-alarm-01 经真实 broker MQTT QoS1 上报，GET `/api/v1/telemetry/datas/current/{id}` 实际读回七个 imou 告警字段 |
| 地址隐私 | stream_url 按需请求返回合成 HLS，HTTP Cache-Control=no-store、Pragma=no-cache；平台遥测无 URL 字段 |
| 重启 | 重启 connector 后平台绑定恢复；模拟云重放同一 msgId，持久去重生效，遥测所有字段 ts 保持不变 |
| 解绑 | 平台 DELETE `/api/v1/device/{id}` 实际成功，通知/对账后 connector state 查询拒绝；测试设备已删除 |

原始无秘密结论存 `.local/platform/evidence.json`；含账号、token、绑定 voucher 的材料保留本地私有文件，不能提交 Git。结果已由主执行核对后归档。

## 重现与保留状态

使用脚本前先阅读其本地状态，避免在已完成实例重复执行 identity generation=1。`setup.py` 仅用于新建，不可对现有证据目录再次运行；它会生成新的 .env。`config/native/prepare.py --bootstrap` 从官方镜像提取并应用数据库结构；`accept.py` 注册插件与签发身份，`bind.py` 发现/绑定/读回，`lifecycle.py` 验证 HLS、重启与实际删除。驱动需在独立目录以 `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o ../synthetic-driver .` 编译。

本次所有操作限本项目。容器、网络和卷均带 `imou-qa-01a2bf13` 前缀；验收完成后已停止本项目容器，保留网络、数据卷与本地证据便于复查。清理时使用本目录 `docker compose down`，若确认不再需要证据再指定 `-v`，不得操作其他项目。
