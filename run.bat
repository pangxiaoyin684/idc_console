@echo off
chcp 65001 > nul
echo ========================================================
echo   IDC Console - 云基础设施管理控制台 容器化一键启动
echo ========================================================
echo.

echo 正在检查 Docker 环境...
docker --version > nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] 未检测到 Docker 环境，请先安装并启动 Docker Desktop。
    pause
    exit /b 1
)

echo [1/2] 正在构建并启动容器集群 (应用 + MySQL 8.0 + Redis)...
echo [提示] 容器已设置严格的 CPU 与内存上限保护，不会占用宿主机过多资源。
echo.

docker compose -f docker/docker-compose.yml up -d --build

if %errorlevel% equ 0 (
    echo.
    echo ========================================================
    echo   [成功] IDC Console 已在容器内成功启动！
    echo.
    echo   - 控制台访问地址: http://localhost:1314
    echo   - 默认管理员账号: admin
    echo   - 默认管理员密码: Admin@123456
    echo   - 数据库外部映射: localhost:33066
    echo.
    echo   - 查看实时日志指令: docker compose -f docker/docker-compose.yml logs -f idc-app
    echo   - 停止服务指令:     docker compose -f docker/docker-compose.yml down
    echo ========================================================
) else (
    echo.
    echo [错误] 容器启动失败，请检查 Docker 日志。
)

pause
