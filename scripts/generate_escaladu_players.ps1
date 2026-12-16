param([string]$Output = "escaladu/players.json")

$ErrorActionPreference = 'Stop'
$source = 'https://huggingface.co/datasets/minmaxxxer/transfermarkt-player-market-values-2026-11/resolve/main/transfermarkt_player_market_values_2026_11.csv'
$temp = Join-Path ([System.IO.Path]::GetTempPath()) 'escaladu_players_2026_11.csv'
Invoke-WebRequest -Uri $source -OutFile $temp
$ranked = Import-Csv -LiteralPath $temp | Where-Object { $_.market_value_eur } | Sort-Object { [long]$_.market_value_eur } -Descending
# A lista global quase não traz goleiros entre os 200 primeiros. Mantemos os 185
# jogadores de linha mais valiosos e reservamos 15 vagas aos goleiros mais valiosos
# para que o leilão consiga oferecer aproximadamente 1,5 goleiro por participante.
$rows = @($ranked | Where-Object position_group -eq 'Goalkeeper' | Select-Object -First 15)
$rows += @($ranked | Where-Object position_group -ne 'Goalkeeper' | Select-Object -First 185)
$rows = @($rows | Sort-Object { [long]$_.market_value_eur } -Descending)

function Slots($row) {
  switch -Regex ($row.position) {
    'Goalkeeper' { return @('GOL') }
    'Centre-Back|Sweeper' { return @('ZAG') }
    'Left-Back|Left Midfield' { return @('ME', 'ZAG') }
    'Right-Back|Right Midfield' { return @('MD', 'ZAG') }
    'Defensive Midfield' { return @('MC', 'ZAG') }
    'Central Midfield' { return @('MC') }
    'Attacking Midfield|Second Striker' { return @('MC', 'ATA') }
    'Left Winger' { return @('ME', 'ATA') }
    'Right Winger' { return @('MD', 'ATA') }
    'Centre-Forward|Striker' { return @('ATA') }
    default {
      switch ($row.position_group) {
        'Goalkeeper' { return @('GOL') }
        'Defender' { return @('ZAG') }
        'Midfielder' { return @('MC') }
        default { return @('ATA') }
      }
    }
  }
}

$result = foreach ($row in $rows) {
  [ordered]@{
    id = [string]$row.player_id
    name = $row.name
    club = $row.club
    position = $row.position
    slots = @(Slots $row)
    value = [math]::Round(([double]$row.market_value_eur / 1000000), 1)
  }
}
$result | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $Output -Encoding utf8
Write-Host "EscalaDu: $($result.Count) jogadores gerados a partir do recorte de 19/11/2026"
