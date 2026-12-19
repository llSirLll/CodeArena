@echo off
cd /d "%~dp0"
for /d %%G in ("%ProgramFiles%\PostgreSQL\*") do if exist "%%G\bin\pg_ctl.exe" if exist ".local\data\PG_VERSION" (
  for /f %%V in (.local\data\PG_VERSION) do if "%%~nxG"=="%%V" "%%G\bin\pg_ctl.exe" stop -D ".local\data" -m fast
)
