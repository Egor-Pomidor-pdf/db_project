$configFile = Join-Path (Get-Location) '.env'
$lines = Get-Content -LiteralPath '.env.example' | ForEach-Object {
    if ($_ -match '^(MIGRATION_PASS|DB_PASS|ADMIN_PASSWORD|SECRET_KEY|REFRESH_SECRET_KEY)=$') {
        $randomBytes = New-Object byte[] 32
        [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($randomBytes)
        $_ + [BitConverter]::ToString($randomBytes).Replace('-', '')
    } else {
        $_
    }
}
New-Item -Path $configFile -ItemType File -Value ($lines -join [Environment]::NewLine) -ErrorAction Stop | Out-Null
