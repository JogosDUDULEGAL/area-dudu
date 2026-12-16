param(
  [Parameter(Mandatory = $true)][string]$Source,
  [string]$Output = "palavriadu/words.json",
  [string]$Missing = "palavriadu/words-missing.json"
)

$ErrorActionPreference = 'Stop'
$text = Get-Content -LiteralPath $Source -Raw
$entries = @{}
foreach ($line in ($text -split "`r?`n")) {
  foreach ($match in [regex]::Matches($line, '(?:^|\s)(\d{1,3})\s+([^\d=]+?)(?=\s+\d{1,3}\s+|\s*$)')) {
    $number = [int]$match.Groups[1].Value
    $word = ($match.Groups[2].Value -replace '\s+', ' ').Trim()
    if ($word -and $word -ne 'Palavra') { $entries[$number] = $word }
  }
}

function PlainText([string]$value) {
  $value = $value -replace '_', '' -replace '\s+', ' '
  $value = $value -replace '\s*\(ex\.:.*$', '' -replace '\s*….*$', ''
  $value = $value -replace '\bObjecto\b', 'Objeto' -replace '\bobjecto\b', 'objeto'
  $value = $value -replace '\bAcção\b', 'Ação' -replace '\bacção\b', 'ação'
  $value = $value -replace '\bCaracter\b', 'Caráter' -replace '\bcarácter\b', 'caráter'
  $value = $value -replace '\bFacto\b', 'Fato' -replace '\bfacto\b', 'fato'
  $value = $value -replace '\bÓptico\b', 'Ótico' -replace '\bóptico\b', 'ótico'
  $value = $value.Trim(' ', '.', ';', ':', '…')
  if (-not $value) { return '' }
  return $value.Substring(0, 1).ToUpperInvariant() + $value.Substring(1)
}

function ResolveClass($senses) {
  $grammar = (($senses | ForEach-Object { [string]$_.gramGrp }) -join ' ').ToLowerInvariant()
  $classes = [System.Collections.Generic.List[string]]::new()
  if ($grammar -match '(^|\s|\.)v\.|verbo') { $classes.Add('Verbo') }
  if ($grammar -match 'adj') { $classes.Add('Adjetivo') }
  if ($grammar -match '(^|\s)(m|f)\.|subst|nome') { $classes.Add('Substantivo') }
  if ($classes.Count -eq 0) { $classes.Add('Substantivo') }
  return @($classes | Select-Object -Unique)
}

function ResolveDefinition($senses) {
  $definitions = @($senses | ForEach-Object { if ($_.def) { PlainText ([string]$_.def) } } | Where-Object { $_ })
  if ($definitions.Count -eq 0) { return '' }
  $notReference = @($definitions | Where-Object { $_ -notmatch '^(Cf\.|Veja|O mesmo que)\b' })
  $chosen = if ($notReference.Count) { $notReference[0] } else { $definitions[0] }
  $chosen = $chosen -replace '^O mesmo que\s+', ''
  $chosen = $chosen -replace '\s*Cf\..*$', ''
  $chosen = $chosen.Trim(' ', '.', ';', ':')
  if ($chosen.Length -gt 360) { $chosen = $chosen.Substring(0, 360).TrimEnd() }
  return $chosen
}

$words = [System.Collections.Generic.List[object]]::new()
$missingWords = [System.Collections.Generic.List[object]]::new()
$requests = @($entries.GetEnumerator() | Sort-Object Key | ForEach-Object {
  [pscustomobject]@{ number = $_.Key; word = $_.Value }
})
$responses = @($requests | ForEach-Object -Parallel {
  $item = $_
  $encoded = [uri]::EscapeDataString($item.word.ToLowerInvariant())
  try {
    $page = $null
    try { $page = (Invoke-WebRequest -Uri "https://dicionario.priberam.org/$encoded" -TimeoutSec 25).Content } catch { $page = $null }
    $jsonMatch = if ($page) { [regex]::Match($page, '<script type="application/ld\+json">(\{[^<]+"@type":"DefinedTerm"[^<]+\})</script>') } else { $null }
    if ($jsonMatch -and $jsonMatch.Success) {
      $term = $jsonMatch.Groups[1].Value | ConvertFrom-Json
      $metaMatch = [regex]::Match($page, 'Significado de [^,]+,\s*([^:]+):')
      [pscustomobject]@{ number = $item.number; word = $item.word; xml = $null; fallbackDefinition = $term.description; fallbackGrammar = $metaMatch.Groups[1].Value; reason = $null }
      return
    }
    $data = @()
    try { $data = @(Invoke-RestMethod -Uri "https://api.dicionario-aberto.net/word/$encoded" -TimeoutSec 25) } catch { $data = @() }
    if ($data.Count -and $data[0] -and $data[0].xml) {
      [pscustomobject]@{ number = $item.number; word = $item.word; xml = $data[0].xml; fallbackDefinition = $null; fallbackGrammar = $null; reason = $null }
    } else {
      throw 'verbete ausente nas duas fontes'
    }
  } catch {
    [pscustomobject]@{ number = $item.number; word = $item.word; xml = $null; fallbackDefinition = $null; fallbackGrammar = $null; reason = $_.Exception.Message }
  }
} -ThrottleLimit 24)

foreach ($item in ($responses | Sort-Object number)) {
  try {
    if ($item.xml) {
      $xmlText = [string]@($item.xml)[0]
      $xml = [xml]$xmlText
      $senses = @($xml.entry.sense)
      $definition = ResolveDefinition $senses
      $classes = @(ResolveClass $senses)
    } elseif ($item.fallbackDefinition) {
      $parts = @([string]$item.fallbackDefinition -split ';' | ForEach-Object { $_.Trim() } | Where-Object { $_ })
      $take = if (($item.number % 5 -eq 0) -and $parts.Count -gt 1) { 2 } else { 1 }
      $definition = PlainText (($parts | Select-Object -First $take) -join '. ')
      $grammar = ([string]$item.fallbackGrammar).ToLowerInvariant()
      $classes = @()
      if ($grammar -match 'verbo') { $classes += 'Verbo' }
      if ($grammar -match 'adje') { $classes += 'Adjetivo' }
      if ($grammar -match 'nome|substantivo') { $classes += 'Substantivo' }
      if ($classes.Count -eq 0) { $classes = @('Substantivo') }
    } else {
      throw $(if ($item.reason) { $item.reason } else { 'verbete ausente' })
    }
    if (-not $definition) { throw 'definição ausente' }
    $words.Add([ordered]@{
      word = $item.word
      classes = @($classes | Select-Object -Unique)
      definition = $definition
    })
  } catch {
    $missingWords.Add([ordered]@{ number = $item.number; word = $item.word; reason = $_.Exception.Message })
  }
}

$words | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $Output -Encoding utf8
$missingWords | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $Missing -Encoding utf8
Write-Host "Importadas: $($words.Count); sem verbete: $($missingWords.Count); posições legíveis: $($entries.Count)"
