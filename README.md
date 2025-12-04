# ltApi

- 管理服务：`cmd/manage`，默认监听 `:8090`
- 小程序服务：`cmd/app`，默认监听 `:8091`
- 接口风格：统一使用 `POST`；如需 `GET` 单点告知。
- JWT：算法 `HS256`，密钥 `lantunzhipin`

## 配置
- 配置文件：`ltApi/configs/config.yaml`
- 可使用环境变量覆盖：如 `JWT_SECRET`、`DB_DSN`、`REDIS_ADDR`、`GIN_MODE`

## 本地启动
- 编译：
  - `go build -o bin/manage ./cmd/manage`
  - `go build -o bin/app ./cmd/app`
- 运行：
  - Windows：`./bin/manage.exe`、`./bin/app.exe`
  - Linux：`./bin/manage`、`./bin/app`

## Air 热加载
- 安装：`go install github.com/cosmtrek/air@latest`
- 在 `ltApi` 目录运行：`air`
- 默认热编译运行 `cmd/manage`，配置位于 `ltApi/.air.toml`

## Docker 部署
- 构建镜像：
  - `docker build -f ltApi/deploy/Dockerfile.manage -t ltapi-manage:latest .`
  - `docker build -f ltApi/deploy/Dockerfile.app -t ltapi-app:latest .`
- 运行容器：
  - `docker run -p 8090:8090 -e JWT_SECRET=lantunzhipin ltapi-manage:latest`
  - `docker run -p 8091:8091 -e JWT_SECRET=lantunzhipin ltapi-app:latest`

## systemd 部署
- 将二进制与配置放置 `/opt/ltApi`
- 安装服务：
  - `manage`: `ltApi/deploy/systemd/manage.service`
  - `app`: `ltApi/deploy/systemd/app.service`

## 健康检查
- `POST /healthz` 返回 `{ code: 0, message: "ok" }`

## 约定
- 多商户：从 JWT 或 `X-Tenant-Id` 解析 `tenant_id`
- 权限返回：`/auth/profile` 返回 `routeTree`、`permCodes`、`roles`、`dataScope`

## 数据库导入与迁移
- 环境变量 `LANTUN_SQL_PATH` 指向 `lantundata.sql` 路径
- 运行导入：
  - `go build -o bin/migrate ./cmd/migrate`
  - `LANTUN_SQL_PATH=/path/to/lantundata.sql ./bin/migrate`
- 仅执行 `lt_` 前缀相关语句；如不存在会忽略错误。
