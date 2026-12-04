# Sends one line to the owner's Telegram. Usage:
#   .\tools\notify-telegram.ps1 -Message "Wallhue: ..."
# Requires D:\wallhue\.telegram.json (gitignored) with:
#   { "token": "<bot token from @BotFather>", "chat_id": <your chat id> }
param([Parameter(Mandatory = $true)][string]$Message)

$cfgPath = Join-Path (Split-Path $PSScriptRoot -Parent) ".telegram.json"
if (-not (Test-Path $cfgPath)) {
    Write-Output "notify: .telegram.json missing, skipping"
    exit 0
}
$cfg = Get-Content $cfgPath -Raw | ConvertFrom-Json
if (-not $cfg.token -or -not $cfg.chat_id) {
    Write-Output "notify: token or chat_id missing in .telegram.json, skipping"
    exit 0
}

$uri = "https://api.telegram.org/bot$($cfg.token)/sendMessage"
$payload = @{ chat_id = $cfg.chat_id; text = $Message } | ConvertTo-Json
try {
    Invoke-RestMethod -Uri $uri -Method Post -ContentType "application/json; charset=utf-8" `
        -Body ([System.Text.Encoding]::UTF8.GetBytes($payload)) | Out-Null
    Write-Output "notify: sent"
} catch {
    Write-Output "notify: failed: $($_.Exception.Message)"
}
