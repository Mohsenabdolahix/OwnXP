@echo off
cd /d "%~dp0"
echo OwnXP Team Hub - local preview
echo Open http://127.0.0.1:48764/ in your browser after the server starts.
echo The setup key is in team-data\setup-key.txt. Keep it private.
OwnXP.exe --team-server
pause
