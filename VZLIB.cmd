@echo off
setlocal
title VZLIB - Thu vien sach
set "VZLIB_LANG=vi"
if exist "%~dp0zlib.exe" (
    set "VZLIB_EXE=%~dp0zlib.exe"
) else (
    where zlib.exe >nul 2>&1
    if errorlevel 1 (
        echo LOI: Khong tim thay zlib.exe.
        echo Hay dat zlib.exe canh VZLIB.cmd hoac them vao PATH.
        pause
        exit /b 1
    )
    set "VZLIB_EXE=zlib.exe"
)
if "%~1"=="" (
    "%VZLIB_EXE%" tui
) else (
    "%VZLIB_EXE%" %*
)
set "VZLIB_EXIT=%ERRORLEVEL%"
if not "%VZLIB_EXIT%"=="0" pause
exit /b %VZLIB_EXIT%
