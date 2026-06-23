@echo off
rem Launcher: runs start.ps1 with the execution policy bypassed for this call
rem only (does not change the system policy, needs no admin). Double-click me.
cd /d "%~dp0"
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0start.ps1" %*
echo.
pause
