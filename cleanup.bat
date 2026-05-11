@echo off
chcp 65001 >nul
set /p ans=Очистить все volume файлы окружения? Опасность утери данных.[y/N]:
if /I "%ans%"=="y" (
    docker compose down todoapp-postgres
    rmdir /s /q out\pgdata
    echo Файлы окружения очищены
) else (
    echo Очистка окружения отменена
)
pause