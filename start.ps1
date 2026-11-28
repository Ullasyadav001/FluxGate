Write-Host "Starting FluxGate Stack..." -ForegroundColor Cyan

Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd C:\fluxgate-engine; go run redis_server.go"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd C:\fluxgate-engine; go run dummy_server.go 8081"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd C:\fluxgate-engine; go run dummy_server.go 8082"
Start-Sleep -Seconds 2
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd C:\fluxgate-engine; go run ."

Write-Host "All 4 FluxGate services launched!" -ForegroundColor Green
