param(
  [string]$XmlDirectory = ".palavriadu-xmls/xmls",
  [string]$UnitexCsv = ".unitex-pt-br/data/mirror/DELAS.csv",
  [string]$FrequencyTsv = ".palavras-frequencia/saida/ptbr.tsv",
  [string]$Output = "palavriadu/words.json"
)

$ErrorActionPreference = "Stop"
$unitex = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
Import-Csv -LiteralPath $UnitexCsv | ForEach-Object { [void]$unitex.Add($_.canonical_form.Trim()) }
$frequency = @{}
Import-Csv -LiteralPath $FrequencyTsv -Delimiter "`t" | ForEach-Object { $frequency[$_.palavra] = [int]$_.freq }

$items = [System.Collections.Generic.List[object]]::new()
Get-ChildItem -LiteralPath $XmlDirectory -Filter "*.xml" | Where-Object Name -Match '^[A-Z]\.xml$' | ForEach-Object {
  [xml]$doc = Get-Content -LiteralPath $_.FullName -Raw
  foreach ($entry in $doc.dic.entry) {
    $word = [string]$entry.form.orth
    if ([string]::IsNullOrWhiteSpace($word) -or -not $unitex.Contains($word.ToLowerInvariant())) { continue }
    if ($word -notmatch '^[A-Za-zÀ-ÿ]{4,24}$') { continue }
    foreach ($sense in @($entry.sense)) {
      $gram = ([string]$sense.gramGrp).ToLowerInvariant()
      $classes = @()
      if ($gram -match '(^|\s)(m|f)\.') { $classes += 'Substantivo' }
      if ($gram -match 'adj\.') { $classes += 'Adjetivo' }
      if ($gram -match '(^|\s)v\.') { $classes += 'Verbo' }
      $classes = @($classes | Select-Object -Unique)
      if ($classes.Count -eq 0) { continue }
      $definition = (([string]$sense.def.InnerText -split '«')[0] -replace '_', '' -replace '\s+', ' ').Trim(' ', '.', ';', ':')
      $definition = $definition -replace '(?i)\bacto\b','ato' -replace '(?i)\bacção\b','ação' -replace '(?i)\bdicção\b','dição' -replace '(?i)\bph','f' -replace '(?i)\bth','t'
      if ($definition.Length -lt 5 -or $definition.Length -gt 300) { continue }
      if ($definition -match '(?i)brasão|apelido|nome próprio|província|concelho|freguesia|^\(?v\.|\bcf\.|camões|filinto|camillo|galvão|chrón\.|port\. mon\.|luz e calor') { continue }
      $items.Add([pscustomobject]@{
        word = $word.Substring(0,1).ToUpperInvariant() + $word.Substring(1).ToLowerInvariant()
        classes = $classes
        definition = $definition
      })
      break
    }
  }
}

# Favorece vocábulos marcados como menos usuais no dicionário e distribui letras e classes.
$unique = $items | Sort-Object word -Unique
$selected = [System.Collections.Generic.List[object]]::new()
$classTargets = @{ Substantivo = 300; Adjetivo = 100; Verbo = 100 }
foreach ($className in @('Substantivo','Adjetivo','Verbo')) {
  $pool = @($unique | Where-Object { $_.classes -contains $className } | Sort-Object @{Expression={ if ($frequency.ContainsKey($_.word.ToLowerInvariant())) { $frequency[$_.word.ToLowerInvariant()] } else { 0 } }}, @{Expression={ -$_.word.Length }}, word)
  $letters = $pool | Group-Object { $_.word.Substring(0,1).ToUpperInvariant() }
  $wanted = $classTargets[$className]
  $index = 0
  while (($selected | Where-Object { $_.classes -contains $className }).Count -lt $wanted -and $index -lt 100) {
    foreach ($group in $letters) {
      if (($selected | Where-Object { $_.classes -contains $className }).Count -ge $wanted) { break }
      $candidate = @($group.Group)[$index]
      if ($null -ne $candidate -and -not ($selected.word -contains $candidate.word)) { $selected.Add($candidate) }
    }
    $index++
  }
}

if ($selected.Count -lt 500) {
  foreach ($candidate in ($unique | Sort-Object @{Expression={ if ($frequency.ContainsKey($_.word.ToLowerInvariant())) { $frequency[$_.word.ToLowerInvariant()] } else { 0 } }}, @{Expression={ -$_.word.Length }}, word)) {
    if ($selected.Count -ge 500) { break }
    if (-not ($selected.word -contains $candidate.word)) { $selected.Add($candidate) }
  }
}

if ($selected.Count -ne 500) { throw "Esperadas 500 palavras; obtidas $($selected.Count)" }
$selected | Sort-Object word | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $Output -Encoding utf8
Write-Host "Geradas $($selected.Count) palavras verificadas em $Output"
