@echo off
rem Launcher: runs install-service.ps1 with the execution policy bypassed for
rem this call only. The script self-elevates (UAC prompt) to install the
rem service, so you can just double-click this file.
cd /d "%~dp0"
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install-service.ps1" %*
echo.
pause
