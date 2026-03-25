# Monitoring Stack

当前仓库已经接入一套最小可用的监控平台，核心目标是把应用指标通过 Prometheus 采集，并通过 Grafana provisioning 自动加载面板。

当前默认接入了两个 Go 服务作为示例：

- `risk-system-demo`
- `risk-demo-service`

## 目录说明

- `platform/monitoring/deployments/docker-compose.yml`
  - 本地启动整套监控栈
- `platform/monitoring/prometheus/prometheus.yml`
  - Prometheus 抓取配置
- `platform/monitoring/prometheus/rules/*.yml`
  - 预聚合规则和告警规则
- `platform/monitoring/grafana/provisioning/datasources/datasources.yaml`
  - Grafana 数据源自动配置
- `platform/monitoring/grafana/provisioning/dashboards/dashboard-provider.yaml`
  - Grafana dashboard provider
- `platform/monitoring/grafana/provisioning/dashboards/json/go-service-overview.json`
  - 通用 Go 服务监控模板
- `platform/monitoring/grafana/provisioning/dashboards/json/risk-system-overview.json`
  - 风控服务监控面板

## 主流程

```text
risk-system-demo / risk-demo-service
  -> 暴露 /metrics
  -> Prometheus 定时抓取
  -> Grafana 读取 Prometheus 数据源
  -> 自动加载风险服务面板或通用服务面板
```

## 启动方式

在仓库根目录执行：

```bash
docker compose -f platform/monitoring/deployments/docker-compose.yml up --build
```

启动后访问：

- Grafana: `http://localhost:3000`
- Prometheus: `http://localhost:9090`
- 风控服务: `http://localhost:8081`
- 风控指标: `http://localhost:8081/metrics`
- 通用 Demo 服务: `http://localhost:8082`
- 通用 Demo 指标: `http://localhost:8082/metrics`

Grafana 默认账号：

- 用户名：`admin`
- 密码：`admin123`

## Provisioning 已做的事

当前配置会在 Grafana 启动时自动完成两件事：

1. 加载 `Prometheus`、`Loki`、`Tempo` 数据源
2. 加载 `Monitoring Platform` 文件夹下的 dashboard JSON

因此不需要再手工在 Grafana 页面里创建数据源和面板。

## Risk System Dashboard 包含什么

`risk-system-overview.json` 当前聚焦当前项目已实现的指标：

- 服务存活状态
- HTTP 请求速率
- HTTP 5xx 错误率
- Decision P95 延迟
- Inflight 并发请求数
- 按路由的请求速率
- 按路由的 P95 延迟
- 按决策结果的业务吞吐
- 按原因的决策分布
- Go runtime 与内存指标

同时提供 3 个筛选变量：

- `job`
- `route`
- `decision`

## 通用模板和统一告警

为了把这套监控体系从“单个业务 demo”往“通用监控系统”推进，仓库新增了两类通用资产：

- `platform/monitoring/prometheus/rules/service-alerts.yml`
  - 面向所有应用服务的统一告警规则
- `platform/monitoring/grafana/provisioning/dashboards/json/go-service-overview.json`
  - 面向所有 Go 服务的统一监控模板

统一告警规则覆盖：

- 应用实例存活
- HTTP 5xx 比例过高
- HTTP P95 延迟过高
- 外部依赖错误率过高
- 外部依赖 P95 延迟过高
- 外部依赖重试次数过高
- 外部依赖慢调用过高
- goroutine 数过高
- RSS 内存过高

通用 Go 服务模板覆盖：

- 服务存活
- HTTP 请求速率
- HTTP 5xx 错误率
- HTTP P95 延迟
- 依赖调用速率
- 依赖 P95 延迟
- 依赖错误率
- 依赖 inflight
- 依赖重试
- 依赖慢调用
- goroutines
- 请求按路由拆分
- 内存与 GC 运行时指标

这套模板默认要求服务满足两个前提：

1. 暴露 Prometheus 指标
2. HTTP 指标命名遵循类似 `*_http_requests_total`、`*_http_request_duration_seconds_bucket` 的约定

当前仓库里的 `risk-demo-service` 已经接入这套模板，可以直接在 `Go Service Overview` 里通过 `job` 变量切换查看。
`risk-system-demo` 还额外演示了三类依赖指标：

- `redis`：`profile-cache get`
- `db`：`risk-profile-db select_profile`
- `http`：`fraud-score-service score`

## 客户端封装层

为了让这套监控系统能真正复用于生产服务，仓库已经补了三类依赖客户端封装层：

- `platform/monitoring/package/observability/clienthttp`
  - 包装 `http.Client` 和 `http.RoundTripper`
- `platform/monitoring/package/observability/clientredis`
  - 提供 Redis 风格命令执行封装
- `platform/monitoring/package/observability/clientsql`
  - 提供数据库查询执行封装

这层的目标不是替代具体 SDK，而是统一监控接入方式：

- 业务侧只调用 wrapper
- wrapper 自动记录依赖类型、依赖名、操作名、状态、耗时、inflight
- 后续接真实 `sql.DB`、`go-redis`、外部 HTTP SDK 时，不需要重写监控埋点模式

当前仓库状态：

- `clienthttp` 已支持接近真实生产的 `Do` 和 `RoundTripper` 包装
- `clientsql` 已支持 `QueryContext`、`ExecContext`、`QueryRowContext` 包装
- `clientredis` 已支持通用命令执行包装，后续可直接适配真实 Redis SDK

这层现在还会额外产出两类生产常用指标：

- `*_dependency_retries_total`
- `*_dependency_slow_total`

## 验证步骤

先制造一些业务流量：

```bash
curl -X POST http://localhost:8081/decision \
  -H 'Content-Type: application/json' \
  -d '{"user_id":"u1001","channel":"app","amount":120}'
```

```bash
curl http://localhost:8082/hello
```

再观察 Prometheus 中是否出现这些指标：

- `risk_system_http_requests_total`
- `risk_system_http_request_duration_seconds`
- `risk_system_http_requests_inflight`
- `risk_system_decision_total`
- `risk_system_decision_duration_seconds`

最后到 Grafana 打开 `Risk System Overview`，确认面板开始出数。
再打开 `Go Service Overview`，把 `job` 切到 `risk-demo-service`，确认通用服务模板也开始出数。

## 当前边界

当前 dashboard 主要围绕 metrics 做展示，这和当前项目实现是一致的。仓库虽然已经接入 Loki 和 Tempo，但风控服务本身还没有打通到 Loki 的日志采集展示闭环，所以当前风险服务 dashboard 默认不包含日志面板，避免出现空面板误导。

## 下一步建议

如果要继续把这套监控系统做成“通用平台”，优先顺序建议是：

1. 为更多服务统一复用当前指标埋点中间件
2. 补齐数据库、缓存、外部依赖调用指标
3. 把业务告警规则按服务拆分
4. 再抽象成通用 dashboard 模板
