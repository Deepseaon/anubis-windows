@echo off
rem Launcher: runs generate-key.ps1 with the execution policy bypassed for this
rem call only (does not change the system policy, needs no admin). Double-click me.
cd /d "%~dp0"
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0generate-key.ps1" %*
echo.
pause
