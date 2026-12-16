param([Parameter(Mandatory=$true)][string]$Source)
# Compatibilidade com o comando anterior. A lista enviada para o jogo agora é
# a fonte de clubes, perfis e overalls, em lugar dos valores de mercado.
& (Join-Path $PSScriptRoot 'import_escaladu_players.ps1') -Source $Source
