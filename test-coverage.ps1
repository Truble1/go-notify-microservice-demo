# Script para gerar relatório de cobertura de testes
Write-Host "📊 Gerando Relatório de Cobertura de Testes" -ForegroundColor Cyan
Write-Host ""

# Verificar dependências
Write-Host "📦 Verificando dependências..." -ForegroundColor Yellow
go get github.com/stretchr/testify/assert
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Erro ao baixar dependências" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "🧪 Executando testes com cobertura..." -ForegroundColor Yellow
go test ./... -coverprofile=coverage.out -covermode=atomic -coverpkg=./...

if ($LASTEXITCODE -ne 0) {
    Write-Host ""
    Write-Host "❌ Testes falharam!" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "✅ Testes executados com sucesso!" -ForegroundColor Green
Write-Host ""

Write-Host "📈 Cobertura por Pacote:" -ForegroundColor Cyan
Write-Host ""
go tool cover -func=coverage.out

Write-Host ""
Write-Host "🌐 Gerando relatório HTML..." -ForegroundColor Yellow
go tool cover -html=coverage.out -o coverage.html

if (Test-Path coverage.html) {
    Write-Host "✅ Relatório HTML gerado: coverage.html" -ForegroundColor Green
    Write-Host ""
    Write-Host "📂 Abrindo relatório no navegador..." -ForegroundColor Yellow
    Start-Process coverage.html
    Write-Host ""
    Write-Host "📁 Arquivos gerados:" -ForegroundColor Cyan
    Write-Host "  - coverage.out   (dados de cobertura)" -ForegroundColor Gray
    Write-Host "  - coverage.html  (relatório visual)" -ForegroundColor Gray
} else {
    Write-Host "❌ Erro ao gerar relatório HTML" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "🎯 Meta de Cobertura: 80%" -ForegroundColor Yellow

# Calcular cobertura total
$coverageOutput = go tool cover -func=coverage.out
$totalLine = $coverageOutput | Select-String "total:"
if ($totalLine) {
    $coveragePercent = [regex]::Match($totalLine, "(\d+\.?\d*)%").Groups[1].Value
    Write-Host "📊 Cobertura Atual: $coveragePercent%" -ForegroundColor Cyan
    
    if ([float]$coveragePercent -ge 80) {
        Write-Host "✅ Meta de cobertura atingida!" -ForegroundColor Green
    } else {
        Write-Host "⚠️  Meta de cobertura não atingida (mínimo 80%)" -ForegroundColor Yellow
    }
}

Write-Host ""
Write-Host "🎉 Relatório de cobertura completo!" -ForegroundColor Green
