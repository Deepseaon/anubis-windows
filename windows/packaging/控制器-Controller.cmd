@echo off
rem ============================================================
rem  Start the Anubis Controller (local web management panel).
rem  Opens http://127.0.0.1:7600/ in your browser automatically.
rem  It manages anubis.exe in this folder and reads/writes .env here.
rem  Close this window to stop the controller (does not affect an
rem  anubis already running as a Windows service).
rem ============================================================
cd /d "%~dp0"
"%~dp0anubisctl.exe" --listen 127.0.0.1:7600
pause
