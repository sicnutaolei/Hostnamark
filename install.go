// 安装 / 卸载逻辑（Go 版）
// 安装：复制 exe 到用户目录 WatermarkTool，创建开机自启动快捷方式，立即启动。
// 卸载：结束进程、删除快捷方式、删除安装目录。
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// install 安装水印工具
func install() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	installDir := filepath.Join(os.Getenv("USERPROFILE"), "WatermarkTool")
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return err
	}

	dst := filepath.Join(installDir, "watermark.exe")

	// 若当前 exe 不在安装目录，则复制过去
	curDir, _ := filepath.Abs(filepath.Dir(exePath))
	instDirAbs, _ := filepath.Abs(installDir)
	if curDir != instDirAbs {
		if err := copyFile(exePath, dst); err != nil {
			return err
		}
	}

	// 创建开机自启动快捷方式（PowerShell COM）
	startupFolder := filepath.Join(
		os.Getenv("APPDATA"),
		"Microsoft", "Windows", "Start Menu", "Programs", "Startup",
	)
	shortcutPath := filepath.Join(startupFolder, "WatermarkTool.lnk")

	psScript := fmt.Sprintf(`
$ws = New-Object -ComObject WScript.Shell
$s = $ws.CreateShortcut("%s")
$s.TargetPath = "%s"
$s.WorkingDirectory = "%s"
$s.WindowStyle = 7
$s.IconLocation = "shell32.dll,13"
$s.Save()
`, shortcutPath, dst, installDir)
	cmd := exec.Command("powershell", "-NoProfile", "-Command", psScript)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("创建快捷方式失败: %v, %s", err, string(out))
	}

	// 立即启动水印
	exec.Command(dst).Start()

	fmt.Printf("水印程序已安装到: %s\n", installDir)
	fmt.Printf("开机自启动已设置: %s\n", shortcutPath)
	fmt.Println("水印已启动。")
	return nil
}

// uninstall 卸载水印工具
func uninstall() error {
	installDir := filepath.Join(os.Getenv("USERPROFILE"), "WatermarkTool")
	startupFolder := filepath.Join(
		os.Getenv("APPDATA"),
		"Microsoft", "Windows", "Start Menu", "Programs", "Startup",
	)
	shortcutPath := filepath.Join(startupFolder, "WatermarkTool.lnk")

	// 结束其他水印进程（排除当前进程，避免自杀）
	killOtherWatermarkProcesses()

	// 删除快捷方式
	if err := os.Remove(shortcutPath); err != nil && !os.IsNotExist(err) {
		return err
	}

	// 删除安装目录
	if err := os.RemoveAll(installDir); err != nil {
		return err
	}

	fmt.Printf("已删除快捷方式: %s\n", shortcutPath)
	fmt.Printf("已删除安装目录: %s\n", installDir)
	fmt.Println("卸载完成。")
	return nil
}

// killOtherWatermarkProcesses 结束除当前进程外的所有 watermark.exe 进程
func killOtherWatermarkProcesses() {
	currentPID := os.Getpid()
	out, err := exec.Command("tasklist", "/fi", "imagename eq watermark.exe", "/fo", "csv", "/nh").Output()
	if err != nil {
		return
	}
	// CSV 行格式: "watermark.exe","1234","Console","1","..."
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\",\"")
		if len(parts) < 2 {
			continue
		}
		pidStr := strings.Trim(parts[1], "\"")
		pid, err := strconv.Atoi(pidStr)
		if err != nil || pid == currentPID {
			continue
		}
		exec.Command("taskkill", "/f", "/pid", pidStr).Run()
	}
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
