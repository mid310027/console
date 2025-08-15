@echo off
set MYSQL_HOST=192.168.170.72
set MYSQL_PORT=3306
set MYSQL_USER=root
set MYSQL_PASS=root1688
set MYSQL_DB=GT88Gaming
set ENABLE_LOGGING=true
set ALLOW_INSERT_OPERATION=false
set ALLOW_UPDATE_OPERATION=false
set ALLOW_DELETE_OPERATION=false
set ALLOW_DDL_OPERATION=false
set MYSQL_SSL=false
cd /d "%~dp0mcp-server-mysql"
node dist/index.js 