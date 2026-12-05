@echo off
cd /d "%~dp0"
echo FocusDesk Team Hub - local preview
echo Open http://127.0.0.1:48764/ in your browser after the server starts.
echo The setup key is in team-data\setup-key.txt. Keep it private.
FocusDesk.exe --team-server
pause
