param([string]$Source = 'C:\Users\eduardoqueiroz-ieg\.codex\attachments\70b72c2a-6549-41f2-b92d-5cf22100ab38\Texto colado.txt')
$profiles = @('GOL','DEF','DEF/MC','MC','MC/ATA','ATA')
$profile = ''
$players = @(foreach ($line in Get-Content -LiteralPath $Source) {
  if ($line -match '^([1-6])\. (Goleiros|Defensores|Meio-campistas|Atacantes)') { $profile = $profiles[[int]$Matches[1]-1] }
  elseif ($line -match '^(\d+)\. (\d+) - (.+?) - (.+)$') {
    [ordered]@{id=('fc27-'+$Matches[1]);name=$Matches[3];club=$Matches[4];position=$profile;slots=@($profile.Split('/'));overall=[int]$Matches[2]}
  }
})
if ($players.Count -ne 240) { throw "Esperados 240 jogadores, encontrados $($players.Count)" }
$players | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $PSScriptRoot '..\escaladu\players.json') -Encoding utf8
