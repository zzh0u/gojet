# 应用生命周期与优雅关闭

## 要解决什么

进程启动、收到 `SIGINT`/`SIGTERM`、或初始化中途失败时，需要按依赖关系就绪和释放资源。原先初始化和启动散落在 `newApp` / `ListenAndServe`，`stop()` 只关了 PostgreSQL，HTTP 和 Redis 没有统一收尾，也没有关闭超时。

## 做法

每个组件实现 `Start` 和 `Stop`。`lifecycle.Manager` 按登记顺序启动，按逆序关闭。

登记和启动顺序：

1. PostgreSQL：打开连接池
2. Redis：连接客户端；失败则中止启动，并清理已就绪组件
3. HTTP：`internal/infra/httpserver` 开始监听，`Start` 在监听成功后返回，服务在后台运行

关闭顺序相反：先停 HTTP，再关 Redis，最后关 PostgreSQL。

`newApp` 里会先启动 PostgreSQL 和 Redis，因为迁移、路由组装依赖它们。`run` 再调用 `Manager.Start`，把尚未启动的组件拉起来，当前主要是 HTTP。`Start` 做成可重复调用，已就绪的组件直接返回。

`main` 监听退出信号，把取消信号交给 `app.run`。初始化失败时，对已经登记的组件走同一套关闭流程。

关闭超时由 `app.shutdown_timeout_seconds` 配置，默认 10 秒，环境变量为 `APP_SHUTDOWN_TIMEOUT_SECONDS`。

## 超时策略

超时只约束会等待的组件。HTTP 的 `Shutdown(ctx)` 使用这段倒计时；到期后记录错误，并调用 `Close()` 强制断开剩余连接。

Redis、PostgreSQL 的 `Close()` 不依赖这份倒计时。即使 HTTP 已经超时，管理器仍会继续关闭它们，并等待 `Close` 返回。单个组件失败会记日志，不中断后续关闭。

## 组件约定

- 每个组件自己完成 `Start` / `Stop`，上层只负责按顺序调用。
- 会等待的组件：`Stop` 遵守 `ctx`，超时后返回错误。
- 只释放连接的组件：`Stop` 忽略 `ctx`，保证关闭动作执行完。
- 先登记的组件先启动、后关闭，保证先就绪底层、再启动上层；退出时先停上层、再释放底层。

后续增加 Worker、定时任务时，实现同一套 `Start` / `Stop` 并登记即可。
