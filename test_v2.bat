@echo off
rem Tests de la syntaxe v2 (sans $). Les fichiers sont dans tests\syntaxv2\ et ne
rem compilent qu'avec le build tag "syntaxv2" : go test ./... normal ne les voit pas.
rem
rem   test_v2.bat              -> token, lexer et ast
rem   test_v2.bat token        -> un seul paquet (token | lexer | ast)
rem   test_v2.bat lexer -v     -> arguments en plus passes a go test (-v, -run Interp, ...)
rem   test_v2.bat old          -> les anciens tests (internal\...), pour verifier ce qui casse

setlocal
cd /d "%~dp0"

set "PKG=./tests/syntaxv2/..."
if /i "%~1"=="token" (set "PKG=./tests/syntaxv2/token" & shift)
if /i "%~1"=="lexer" (set "PKG=./tests/syntaxv2/lexer" & shift)
if /i "%~1"=="ast"   (set "PKG=./tests/syntaxv2/ast"   & shift)
if /i "%~1"=="old" (
    go test -count=1 ./internal/...
    exit /b %ERRORLEVEL%
)

set "EXTRA="
:args
if "%~1"=="" goto run
set "EXTRA=%EXTRA% %1"
shift
goto args

:run
echo === go test -tags syntaxv2 %PKG%%EXTRA%
go test -tags syntaxv2 -count=1 %PKG%%EXTRA%
set "RC=%ERRORLEVEL%"
if "%RC%"=="0" (echo === OK : syntaxe v2 conforme) else (echo === ECHEC ^(code %RC%^))
exit /b %RC%
