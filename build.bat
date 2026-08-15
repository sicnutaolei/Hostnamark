@echo off
chcp 65001 >nul
cd /d "%~dp0"

echo ============================================
echo  计算机名称水印工具 - 编译脚本
echo ============================================
echo.

where go >nul 2>nul
if %errorlevel% neq 0 (
    echo [错误] 未检测到 Go 环境，请先安装 Go 1.20+ 并加入 PATH。
    echo 下载地址: https://go.dev/dl/
    pause
    exit /b 1
)

echo [1/2] 正在编译 watermark.exe ...
go build -ldflags "-H windowsgui -s -w" -o watermark.exe .
if %errorlevel% neq 0 (
    echo [错误] 编译失败，请检查上方错误信息。
    pause
    exit /b 1
)

echo [2/2] 编译成功！
echo.
echo 生成文件: %~dp0watermark.exe
echo.
echo 使用方法:
echo   watermark.exe            运行水印
echo   watermark.exe -install   安装并设置开机自启动
echo   watermark.exe -uninstall 卸载
echo.
pause
