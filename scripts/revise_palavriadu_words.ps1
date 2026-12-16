param([string]$Path = "palavriadu/words.json")

$ErrorActionPreference = "Stop"
$words = @(Get-Content -LiteralPath $Path -Raw | ConvertFrom-Json)

function Format-Definition([string]$text) {
  $text = $text.Trim() -replace '\s+', ' '
  $replacements = [ordered]@{
    '\bacto\b'='ato'; '\bacção\b'='ação'; '\baquillo\b'='aquilo'; '\baquelle\b'='aquele'
    '\baquella\b'='aquela'; '\bfórma\b'='forma'; '\bpóde\b'='pode'; '\boccasionar\b'='ocasionar'
    '\bprohibição\b'='proibição'; '\bannexo\b'='anexo'; '\baccessório\b'='acessório'
    '\bobjecto\b'='objeto'; '\bsêr\b'='ser'; '\bdifficuldade\b'='dificuldade'
    '\bdifficilmente\b'='dificilmente'; '\bdifferente\b'='diferente'; '\bphenómeno\b'='fenômeno'
    '\bobjectos\b'='objetos'; '\bpessôas\b'='pessoas'; '\bpessôa\b'='pessoa'; '\bbôa\b'='boa'
    '\bdeante\b'='diante'; '\bdifferentes\b'='diferentes'; '\bsyllábicas\b'='silábicas'
    '\binnocentes\b'='inocentes'; '\blabirintho\b'='labirinto'; '\bactos\b'='atos'
    '\bcôr\b'='cor'; '\btêr\b'='ter'; '\blêr\b'='ler'; '\bproducção\b'='produção'
    '\bacêrto\b'='acerto'; '\boppor\b'='opor'; '\bvallado\b'='valado'; '\bdomesticos\b'='domésticos'
    '\brefôrço\b'='reforço'; '\bannunciar\b'='anunciar'; '\bêste\b'='este'; '\bêsses\b'='esses'
    '\bfacto\b'='fato'; '\boffensa\b'='ofensa'; '\battribue\b'='atribui'; '\banimaes\b'='animais'
    '\bdifferença\b'='diferença'; '\badherente\b'='aderente'; '\bá\b'='à'
    '\bvêr\b'='ver'; '\bmolle\b'='mole'; '\bliquido\b'='líquido'; '\bfroixo\b'='frouxo'
    '\binoffensivo\b'='inofensivo'; '\bapplicação\b'='aplicação'; '\bgriphos\b'='grifos'
    '\bsupplicar\b'='suplicar'; '\bofficiaes\b'='oficiais'; '\bcòpar\b'='copar'; '\bperdôa\b'='perdoa'
    '\bjôgo\b'='jogo'; '\bathletas\b'='atletas'; '\bofficina\b'='oficina'; '\btypográphica\b'='tipográfica'
    '\bantipáthico\b'='antipático'
  }
  foreach ($pair in $replacements.GetEnumerator()) { $text = $text -replace $pair.Key, $pair.Value }
  $text = $text -replace '^O mesmo que\s+(.+)$', 'Outro nome para $1'
  $text = $text -replace '\s*\((?:V\.|Cf\.)[^)]*\)\s*', ' '
  $text = $text -replace '\^(?:1|2|3)', ''
  $text = $text.Trim(' ','.',';',':')
  if ($text.Length -gt 0) { $text = $text.Substring(0,1).ToUpperInvariant() + $text.Substring(1) }
  return $text
}

foreach ($word in $words) { $word.definition = Format-Definition $word.definition }

$requested = @(
  [pscustomobject]@{word='Almotolia';classes=@('Substantivo');definition='Vasilha de bico comprido usada para colocar óleo em peças e mecanismos'},
  [pscustomobject]@{word='Alféloa';classes=@('Substantivo');definition='Massa de açúcar ou melaço levada ao ponto para fazer doces'},
  [pscustomobject]@{word='Marralhar';classes=@('Verbo');definition='Insistir com teimosia na tentativa de convencer alguém'},
  [pscustomobject]@{word='Engazopar';classes=@('Verbo');definition='Enganar alguém com habilidade ou passar a perna em outra pessoa'},
  [pscustomobject]@{word='Cambito';classes=@('Substantivo');definition='Perna muito fina'},
  [pscustomobject]@{word='Temple';classes=@('Substantivo');definition='Nome antigo dado à ordem militar dos Templários'},
  [pscustomobject]@{word='Alcatruz';classes=@('Substantivo');definition='Vaso preso a uma roda para tirar água de poços e noras'},
  [pscustomobject]@{word='Samburá';classes=@('Substantivo');definition='Cesto de cipó em que o pescador leva isca e guarda peixes'},
  [pscustomobject]@{word='Escolástico';classes=@('Substantivo','Adjetivo');definition='Estudante ou partidário da filosofia ensinada nas escolas medievais'},
  [pscustomobject]@{word='Sachola';classes=@('Substantivo');definition='Espécie de enxada pequena usada para revolver a terra'},
  [pscustomobject]@{word='Bestunto';classes=@('Substantivo');definition='Outro nome para a cabeça ou para a capacidade de pensar'},
  [pscustomobject]@{word='Zurrapa';classes=@('Substantivo');definition='Vinho de qualidade ruim ou que já está estragado'},
  [pscustomobject]@{word='Peralvilho';classes=@('Substantivo','Adjetivo');definition='Pessoa afetada que exagera no capricho da roupa e dos modos'},
  [pscustomobject]@{word='Sal';classes=@('Substantivo');definition='Substância cristalina de sabor característico usada para temperar e conservar alimentos'},
  [pscustomobject]@{word='Sovela';classes=@('Substantivo');definition='Ferramenta pontuda de sapateiro usada para furar o couro antes de costurar'},
  [pscustomobject]@{word='Sericaia';classes=@('Substantivo');definition='Doce assado feito com ovos, leite, açúcar e canela'},
  [pscustomobject]@{word='Betarda';classes=@('Substantivo');definition='Ave pernalta de corpo grande que vive em campos e grandes planícies'},
  [pscustomobject]@{word='Valdevinos';classes=@('Substantivo');definition='Indivíduo vadio que gosta de festas e da vida boêmia'},
  [pscustomobject]@{word='Gomil';classes=@('Substantivo');definition='Jarro de boca estreita usado para servir água ou lavar as mãos'},
  [pscustomobject]@{word='Fateixa';classes=@('Substantivo');definition='Espécie de âncora usada para fundear barcos pequenos'},
  [pscustomobject]@{word='Barafustar';classes=@('Verbo');definition='Mexer o corpo com força para se soltar ou para mostrar fúria'},
  [pscustomobject]@{word='Abrunho';classes=@('Substantivo');definition='Fruto do abrunheiro semelhante a uma pequena ameixa azulada'},
  [pscustomobject]@{word='Bilra';classes=@('Verbo');definition='Trabalha uma renda entrelaçando fios com pequenos bilros'},
  [pscustomobject]@{word='Madraço';classes=@('Substantivo','Adjetivo');definition='Pessoa preguiçosa que evita trabalhar'},
  [pscustomobject]@{word='Escabelo';classes=@('Substantivo');definition='Banquinho baixo usado para apoiar e descansar os pés'},
  [pscustomobject]@{word='Tijuco';classes=@('Substantivo');definition='Charco ou terreno cheio de lama em que é fácil atolar'},
  [pscustomobject]@{word='Algar';classes=@('Substantivo');definition='Cavidade natural profunda aberta na terra ou em uma rocha'},
  [pscustomobject]@{word='Capilé';classes=@('Substantivo');definition='Refresco preparado com água e xarope feito da planta avenca'},
  [pscustomobject]@{word='Aduela';classes=@('Substantivo');definition='Cada uma das peças curvas de madeira que formam o corpo de um barril'},
  [pscustomobject]@{word='Cacimba';classes=@('Substantivo');definition='Poço raso cavado em terreno úmido para recolher água'},
  [pscustomobject]@{word='Caliginoso';classes=@('Adjetivo');definition='Tão escuro ou nebuloso que quase não permite enxergar'},
  [pscustomobject]@{word='Concupiscência';classes=@('Substantivo');definition='Desejo muito intenso de prazer ou de possuir alguma coisa'},
  [pscustomobject]@{word='Defenestrar';classes=@('Verbo');definition='Atirar uma pessoa ou um objeto para fora de uma janela'},
  [pscustomobject]@{word='Escólio';classes=@('Substantivo');definition='Nota curta escrita para explicar ou comentar um texto antigo'},
  [pscustomobject]@{word='Estólido';classes=@('Adjetivo');definition='Pessoa que demonstra pouca inteligência ou falta de bom senso'},
  [pscustomobject]@{word='Hecatombe';classes=@('Substantivo');definition='Acontecimento violento que provoca grande destruição ou muitas mortes'},
  [pscustomobject]@{word='Ignívomo';classes=@('Adjetivo');definition='Que lança fogo ou expele material em chamas'},
  [pscustomobject]@{word='Lacônico';classes=@('Adjetivo');definition='Que se expressa usando pouquíssimas palavras'},
  [pscustomobject]@{word='Nefelibata';classes=@('Substantivo','Adjetivo');definition='Pessoa sonhadora que vive distante dos assuntos práticos'},
  [pscustomobject]@{word='Pusilânime';classes=@('Adjetivo');definition='Pessoa sem coragem que se assusta ou desiste com facilidade'},
  [pscustomobject]@{word='Ubérrimo';classes=@('Adjetivo');definition='Extremamente fértil ou capaz de produzir com muita abundância'},
  [pscustomobject]@{word='Abulia';classes=@('Substantivo');definition='Falta de vontade que impede uma pessoa de tomar decisões ou agir'},
  [pscustomobject]@{word='Acídia';classes=@('Substantivo');definition='Desânimo profundo acompanhado de indiferença e falta de iniciativa'},
  [pscustomobject]@{word='Abscôndito';classes=@('Adjetivo');definition='Mantido escondido ou colocado em um lugar difícil de encontrar'},
  [pscustomobject]@{word='Alvíssaras';classes=@('Substantivo');definition='Recompensa dada a quem traz uma notícia muito esperada ou feliz'},
  [pscustomobject]@{word='Anátema';classes=@('Substantivo');definition='Condenação solene lançada contra uma pessoa ou uma ideia'},
  [pscustomobject]@{word='Apócrifo';classes=@('Adjetivo');definition='Texto de autoria duvidosa ou que não é reconhecido como autêntico'},
  [pscustomobject]@{word='Atávico';classes=@('Adjetivo');definition='Característica herdada de antepassados muito distantes'},
  [pscustomobject]@{word='Cizânia';classes=@('Substantivo');definition='Intriga criada para provocar desentendimento entre pessoas'},
  [pscustomobject]@{word='Contumaz';classes=@('Adjetivo');definition='Que insiste repetidamente no mesmo comportamento ou erro'},
  [pscustomobject]@{word='Deliquescente';classes=@('Adjetivo');definition='Que absorve umidade do ar até começar a se dissolver'},
  [pscustomobject]@{word='Empáfia';classes=@('Substantivo');definition='Orgulho exagerado demonstrado por gestos ou palavras arrogantes'},
  [pscustomobject]@{word='Escaninho';classes=@('Substantivo');definition='Compartimento pequeno usado para guardar papéis ou objetos miúdos'},
  [pscustomobject]@{word='Filáucia';classes=@('Substantivo');definition='Amor excessivo que uma pessoa sente por si mesma'},
  [pscustomobject]@{word='Inócuo';classes=@('Adjetivo');definition='Que não causa dano nem produz efeito prejudicial'},
  [pscustomobject]@{word='Obnubilado';classes=@('Adjetivo');definition='Com o pensamento confuso ou a capacidade de perceber prejudicada'},
  [pscustomobject]@{word='Oprobrioso';classes=@('Adjetivo');definition='Que provoca vergonha pública ou grande desonra'},
  [pscustomobject]@{word='Recôndito';classes=@('Adjetivo');definition='Escondido em um lugar muito afastado ou difícil de alcançar'},
  [pscustomobject]@{word='Anódino';classes=@('Adjetivo');definition='Que não causa dor, dano ou impressão marcante'},
  [pscustomobject]@{word='Apedeuta';classes=@('Substantivo','Adjetivo');definition='Pessoa sem instrução ou conhecimento sobre determinado assunto'},
  [pscustomobject]@{word='Cônscio';classes=@('Adjetivo');definition='Que tem plena consciência do que faz ou do que acontece'},
  [pscustomobject]@{word='Coruscante';classes=@('Adjetivo');definition='Que emite clarões rápidos ou brilha de maneira intensa'},
  [pscustomobject]@{word='Deletério';classes=@('Adjetivo');definition='Que prejudica a saúde ou produz consequências destrutivas'},
  [pscustomobject]@{word='Desiderato';classes=@('Substantivo');definition='Objetivo desejado que se pretende alcançar'},
  [pscustomobject]@{word='Diatribe';classes=@('Substantivo');definition='Crítica longa e agressiva dirigida contra alguém ou alguma coisa'},
  [pscustomobject]@{word='Eflúvio';classes=@('Substantivo');definition='Emanação quase imperceptível que se desprende de um corpo'},
  [pscustomobject]@{word='Encômio';classes=@('Substantivo');definition='Discurso ou texto feito para elogiar alguém'},
  [pscustomobject]@{word='Estentóreo';classes=@('Adjetivo');definition='Que possui uma voz extremamente forte e retumbante'},
  [pscustomobject]@{word='Exórdio';classes=@('Substantivo');definition='Parte inicial de um discurso usada para apresentar o assunto'},
  [pscustomobject]@{word='Facúndia';classes=@('Substantivo');definition='Facilidade para falar de modo claro, elegante e convincente'},
  [pscustomobject]@{word='Numinoso';classes=@('Adjetivo');definition='Que desperta a sensação misteriosa de estar diante do sagrado'},
  [pscustomobject]@{word='Fulgurante';classes=@('Adjetivo');definition='Que brilha intensamente ou aparece com efeito impressionante'},
  [pscustomobject]@{word='Idiossincrasia';classes=@('Substantivo');definition='Conjunto de características próprias que distingue uma pessoa ou um grupo'},
  [pscustomobject]@{word='Inelutável';classes=@('Adjetivo');definition='Que não pode ser evitado ou vencido por nenhum esforço'},
  [pscustomobject]@{word='Insigne';classes=@('Adjetivo');definition='Que se destaca por qualidades extraordinárias ou grande importância'},
  [pscustomobject]@{word='Jaez';classes=@('Substantivo');definition='Conjunto de arreios usados para ornamentar ou equipar um animal de montaria'},
  [pscustomobject]@{word='Lôbrego';classes=@('Adjetivo');definition='Muito escuro, triste ou capaz de causar medo'},
  [pscustomobject]@{word='Obséquio';classes=@('Substantivo');definition='Favor ou gentileza feita para ajudar ou agradar outra pessoa'},
  [pscustomobject]@{word='Perfídia';classes=@('Substantivo');definition='Traição praticada por alguém que fingia lealdade ou amizade'},
  [pscustomobject]@{word='Quiescente';classes=@('Adjetivo');definition='Que permanece em repouso ou temporariamente sem atividade'},
  [pscustomobject]@{word='Sempiterno';classes=@('Adjetivo');definition='Que parece durar para sempre ou não ter fim'},
  [pscustomobject]@{word='Taciturno';classes=@('Adjetivo');definition='Pessoa silenciosa, fechada e pouco disposta a conversar'},
  [pscustomobject]@{word='Vicissitude';classes=@('Substantivo');definition='Mudança inesperada de circunstâncias que altera o rumo da vida'},
  [pscustomobject]@{word='Acrasia';classes=@('Substantivo');definition='Falta de domínio próprio que leva alguém a agir contra o que considera melhor'},
  [pscustomobject]@{word='Acendrar';classes=@('Verbo');definition='Purificar uma substância ou aperfeiçoar uma qualidade até o grau máximo'},
  [pscustomobject]@{word='Apodítico';classes=@('Adjetivo');definition='Apresentado como verdade indiscutível que não admite contestação'},
  [pscustomobject]@{word='Cediço';classes=@('Adjetivo');definition='Alimento alterado pelo tempo ou ideia repetida que perdeu a novidade'},
  [pscustomobject]@{word='Elucubração';classes=@('Substantivo');definition='Trabalho intelectual produzido depois de longa reflexão'},
  [pscustomobject]@{word='Fâmulo';classes=@('Substantivo');definition='Criado ou ajudante que presta serviços domésticos a alguém'},
  [pscustomobject]@{word='Fastígio';classes=@('Substantivo');definition='Ponto mais alto de uma construção, carreira ou período histórico'},
  [pscustomobject]@{word='Frugal';classes=@('Adjetivo');definition='Refeição simples e moderada sem luxo nem excesso'},
  [pscustomobject]@{word='Inextricável';classes=@('Adjetivo');definition='Tão complicado ou emaranhado que não pode ser resolvido'},
  [pscustomobject]@{word='Misantropo';classes=@('Substantivo','Adjetivo');definition='Pessoa que evita o convívio e demonstra aversão à humanidade'},
  [pscustomobject]@{word='Panaceia';classes=@('Substantivo');definition='Solução apresentada como remédio capaz de resolver todos os problemas'},
  [pscustomobject]@{word='Prolixo';classes=@('Adjetivo');definition='Que usa palavras demais e demora muito para concluir uma explicação'},
  [pscustomobject]@{word='Sorumbático';classes=@('Adjetivo');definition='Pessoa fechada, triste e de aparência pouco sociável'}
)

$existing = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
foreach ($word in $words) { [void]$existing.Add($word.word) }
$toAdd = @($requested | Where-Object { -not $existing.Contains($_.word) })

$ranked = @($words | Sort-Object @{Expression={
  $score = 0
  if ($_.definition -match '^Outro nome para') { $score += 15 }
  elseif ($_.definition -match 'Diz-se|Relativo a|Que é|Que tem') { $score += 4 }
  if ($_.definition -match '\?') { $score += 20 }
  if ($_.definition.Length -lt 22) { $score += 3 }
  if ($_.word -in @('Abrir','Abraçar','Aderir','Universidade','Útil','Virgem')) { $score += 8 }
  $score
};Descending=$true}, word)
$remove = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
for ($i=0; $i -lt $toAdd.Count; $i++) { [void]$remove.Add($ranked[$i].word) }
$final = @($words | Where-Object { -not $remove.Contains($_.word) }) + $toAdd
$final = @($final | Sort-Object word)

if ($final.Count -ne 500) { throw "A base precisa continuar com 500 palavras; encontrada: $($final.Count)" }
if (($final.word | Select-Object -Unique).Count -ne 500) { throw 'Há palavras repetidas na base' }
foreach ($word in $final) {
  if ($word.word -match '[/\\]' -or $word.word -cmatch '[a-z][A-Z]') { throw "Grafia composta inválida: $($word.word)" }
  if ([string]::IsNullOrWhiteSpace($word.definition)) { throw "Definição vazia: $($word.word)" }
  $word.definition = Format-Definition $word.definition
}

$final | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $Path -Encoding utf8
Write-Host "Base revisada: 500 palavras, $($toAdd.Count) novas entradas verificadas"
