import os
import sys
import shutil

def install():
    # 安装目标目录
    install_dir = os.path.join(os.environ['USERPROFILE'], 'WatermarkTool')
    os.makedirs(install_dir, exist_ok=True)

    # 复制水印脚本
    src = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'watermark.py')
    dst = os.path.join(install_dir, 'watermark.py')
    shutil.copy2(src, dst)

    # 创建启动快捷方式 VBS（静默运行，无命令行窗口）
    vbs_path = os.path.join(install_dir, 'launcher.vbs')
    vbs_content = f'''Set WshShell = CreateObject("WScript.Shell")
WshShell.Run "pythonw \"{dst}\"", 0, False
'''
    with open(vbs_path, 'w', encoding='utf-8') as f:
        f.write(vbs_content)

    # 创建快捷方式到启动文件夹
    startup_folder = os.path.join(
        os.environ['APPDATA'],
        'Microsoft', 'Windows', 'Start Menu', 'Programs', 'Startup'
    )
    shortcut_path = os.path.join(startup_folder, 'WatermarkTool.lnk')

    # 使用 PowerShell 创建快捷方式
    import subprocess
    ps_script = f'''
 = New-Object -ComObject WScript.Shell
 = .CreateShortcut("{shortcut_path}")
.TargetPath = "wscript.exe"
.Arguments = '"{vbs_path}"'
.WorkingDirectory = "{install_dir}"
.WindowStyle = 7
.IconLocation = "shell32.dll,13"
.Save()
'''
    subprocess.run(['powershell', '-Command', ps_script], capture_output=True)

    print(f"安装完成！")
    print(f"水印程序已安装到: {install_dir}")
    print(f"开机自启动已设置: {shortcut_path}")

    # 立即启动水印
    subprocess.Popen(['pythonw', dst], creationflags=0x08000000)

    print("水印已启动。")

if __name__ == '__main__':
    install()
