# Script para rodar todos os testes
Write-Host "🧪 Executando Testes do Notification Microservice" -ForegroundColor Cyan
Write-Host ""

# Cores para output
$successColor = "Green"
$errorColor = "Red"
$infoColor = "Yellow"

# Contador de resultados
$testsPassed = 0
$testsFailed = 0

Write-Host "📦 Verificando dependências..." -ForegroundColor $infoColor
go get github.com/stretchr/testify/assert
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Erro ao baixar dependências de teste" -ForegroundColor $errorColor
    exit 1
}
Write-Host "✅ Dependências OK" -ForegroundColor $successColor
Write-Host ""

Write-Host "🔍 Executando testes unitários..." -ForegroundColor $infoColor
Write-Host ""

# Rodar testes com verbose
go test ./... -v -count=1

if ($LASTEXITCODE -eq 0) {
    Write-Host ""
    Write-Host "✅ Todos os testes passaram!" -ForegroundColor $successColor
} else {
    Write-Host ""
    Write-Host "❌ Alguns testes falharam!" -ForegroundColor $errorColor
    exit 1
}

Write-Host ""
Write-Host "📊 Executando testes com cobertura..." -ForegroundColor $infoColor
go test ./... -coverprofile=coverage.out -covermode=atomic

if ($LASTEXITCODE -eq 0) {
    Write-Host ""
    Write-Host "📈 Relatório de Cobertura:" -ForegroundColor $infoColor
    go tool cover -func=coverage.out
    
    Write-Host ""
    Write-Host "💡 Para visualizar cobertura em HTML, execute:" -ForegroundColor $infoColor
    Write-Host "   go tool cover -html=coverage.out" -ForegroundColor Gray
}

Write-Host ""
Write-Host "🎉 Testes concluídos com sucesso!" -ForegroundColor $successColor
