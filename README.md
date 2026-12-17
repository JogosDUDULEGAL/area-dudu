# Área Dudu — Tier Du, Dusic, PerDufil, PalavriaDu, EscalaDu e Contos de Durmir

## PalavriaDu

Jogo multiplayer de blefe com sete palavras raras. Cada rodada dá 90 segundos para escrever uma definição, mistura os textos dos jogadores a uma alternativa verdadeira e uma falsa, revela os autores e termina com a votação “Cravou!”. A pontuação permanece secreta até o ranking final.

A seleção de 500 vocábulos é validada contra o [Unitex-PB](https://github.com/datasets-br/unitex-pt-br) (LGPL-LR). As definições de referência derivam do [Dicionário Aberto](https://dicionario-aberto.net/recursos) (CC BY-SA 2.5 Portugal). O script `scripts/generate_palavriadu_words.ps1` documenta e reproduz o cruzamento das fontes.

Seis jogos web com interface mobile-first. Os jogos de sala usam Go + WebSocket; Contos de Durmir é um arquivo de enigmas para jogar presencialmente, sem sala.

## Contos de Durmir

Em `/contos-de-durmir`, o arquivo exibe os 50 enigmas enviados, com títulos e ilustrações SVG próprias baseadas apenas nos títulos. As regras aparecem ao entrar: uma pessoa conhece a solução e narra a história; o grupo investiga com perguntas de sim/não/irrelevante. A solução fica oculta até o narrador revelá-la e volta a ficar escondida ao trocar ou fechar uma carta.

Há busca por título ou número, sorteio, navegação anterior/próxima e marcação opcional de contos desvendados em `localStorage`. O progresso pertence apenas a este navegador; o jogo não exige conta nem sala. Histórias e soluções estão em `static/contos/cards.json`, importadas sem reescrita por `node scripts/import_contos.cjs caminho-do-arquivo.txt`.

## EscalaDu

Salas de 2 a 30 técnicos, 30 clubes exclusivos em carrossel manual e seis formações fixas: 1-1-2, 1-2-1, 2-0-2, 1-3, 2-1-1 e 3-1. A base contém as 240 cartas com clubes, perfis e overalls fornecidos para o jogo. `scripts/import_escaladu_players.ps1 -Source caminho-do-arquivo.txt` reproduz a importação.

O leilão oferece exatamente 7 cartas únicas por participante (até 210), com preferência global pelas faixas de overall 10/20/30/25/15%, redistribuição por escassez e prioridade à viabilidade das posições. Cada técnico termina com cinco titulares, sem reservas. Os descartados formam o banco do leilão: só entram para completar vagas pelo menor overall compatível disponível, preservando a possibilidade de completar os demais times. Os híbridos podem trocar de vaga legal durante o leilão, sem mudar a formação.

Cada oferta dura 10 segundos; lances nos últimos 5 acrescentam 1 segundo. Quem não pode comprar e quem lidera o lance passa automaticamente; quando ninguém mais disputa, a oferta se resolve. Sem comprador possível, a carta aparece por 1,5 segundo com aviso antes de avançar. O all-in e todos os lances guardam uma moeda para cada outra vaga restante. O campo e o saldo de todos são públicos e atualizados por WebSocket.

Depois do leilão, todos confirmam sete configurações táticas. O simulador `tactics-v2-interactive` executa 90 ticks em 40 segundos (20 por tempo), com peso competitivo de 65% para qualidade e 35% para táticas/encaixe. Energia, faltas, cartões e expulsões afetam os lances seguintes. Plano e estilo mudam ao vivo, sem cooldown. Uma parcela de 10% dos jogos agenda uma zebra; na copa, 25% são agendados para terminar empatados e ir aos pênaltis. Esses eventos de design são sorteados pelo servidor e não expostos antes do resultado.

O host escolhe todos contra todos ou 3/5/10 rodadas e copa começando na final, semifinal, quartas ou oitavas, conforme o número de participantes. Cada fase espera todos os jogos; as classificações da copa têm animação antes da próxima fase. O host pode jogar novamente com a mesma sala; Novo Campeonato retorna à entrada.

Há 25% de chance de um pênalti no tempo normal. O jogo pausa, anuncia por 1,5 segundo e espera atacante e defensor escolherem um dos cinco cantos, em segredo. Mesmo canto defende; cantos diferentes marcam. A animação dura dois segundos. Disputas da copa usam cinco cobranças por lado e alternadas, com encerramento antecipado quando não há mais possibilidade de empate. O tempo de jogo não corre durante as escolhas e animações.

### Salas personalizadas e persistência

O catálogo público permite pesquisar e criar conjuntos de 14 a 300 cartas, cada uma com nome, overall de 1 a 99, posição e foto opcional (a interface reduz imagens para JPEG). Cada catálogo pode originar várias partidas independentes com seus próprios códigos. A capacidade é `min(30, quantidade de cartas / 7)`, sem repetir cartas na mesma partida.

O arquivo de catálogo é `data/escaladu-custom.json` por padrão. Configure `ESCALADU_DATA_DIR` para apontar a uma pasta em volume persistente, por exemplo `/var/data/escaladu`. O servidor faz gravações atômicas e recarrega o catálogo do arquivo. **Em hospedagem com disco efêmero, os catálogos não sobrevivem a uma nova publicação sem configurar esse volume.** O volume não é criado nem contratado automaticamente pelo projeto.

Verificação: `go test ./...` inclui leilão com 30 participantes, escalações, all-in, passes automáticos, exemplos táticos, pênaltis secretos, copa até o campeão, rematch e catálogo persistido. Para testes rápidos: `go test ./... -short`. `scripts/test_escaladu_v3_ui.cjs` usa Playwright em `.ui-test` e servidor local na porta 8080 para testar desktop e celular, inclusive fotos e partidas personalizadas independentes.

## Rodar localmente

```bash
go mod tidy
go run .
```

Acesse `http://localhost:8080`. O portal permite escolher entre:

- `http://localhost:8080/tier-du`: o Tier Du original.
- `http://localhost:8080/dusic`: o jogo musical de adivinhar anos.
- `http://localhost:8080/perdufil`: o jogo de dedução por dicas com tabuleiro online.
- `http://localhost:8080/palavriadu`: o jogo de palavras e blefes.
- `http://localhost:8080/escaladu`: leilão, escalação e campeonato de futebol.

## PerDufil

Salas para 2 a 10 pessoas. Cada participante escolhe uma cor e um animal exclusivos, lê as regras e joga um dado animado por 2,5 segundos; o resultado fica visível por mais 1 segundo antes da próxima pessoa. O maior resultado começa; empates respeitam a ordem de entrada na sala.

Cada carta pertence a Pessoa, Lugar, Coisa ou Ano e possui 20 dicas. Em cada rodada, um jogador é o mediador e os demais escolhem dicas em sequência. Quem acerta avança pelo número de dicas que sobraram, enquanto o mediador avança pelas dicas reveladas. Instruções de avanço e perda da vez são aplicadas automaticamente.

O tabuleiro possui 64 casas, com uma casa `?` a cada oito espaços até a reta final. Ao cair por pontuação em uma delas, o jogador recebe uma carta-bônus: pode pedir até cinco dicas e fazer um único palpite, valendo 10, 8, 6, 4 ou 2 casas. Vence quem alcançar a casa 64.

O baralho possui 148 cartas: 37 cartas completas em cada categoria, incluindo referências brasileiras. O anfitrião pode expulsar pessoas no lobby e todos podem sair da partida pelo botão compacto no topo.

## Dusic

Cada jogador escolhe nickname e um alfinete exclusivo. Salas com até 10 pessoas usam uma cor; de 11 a 20 usam duas, de 21 a 30 usam três e de 31 a 39 usam quatro cores dentro do mesmo alfinete. A partida tem sete músicas únicas sorteadas da base local de 2.160 faixas.

Um acerto exato vale 100 pontos. Cada ano de diferença reduz 10 pontos, com mínimo de zero. Depois da sétima rodada, o jogo exibe o ranking, o campeão e uma linha do tempo visual de todos os palpites.

A credencial da sala fica salva no navegador. Sair da aba para ouvir ou pesquisar uma música não remove o jogador nem muda sua tela; ao voltar ou recarregar, a sessão é retomada no mesmo ponto.

## Regras e interface

- Rankings: S, A, B, C, E (azul) e F (roxo).
- Três temas por partida, escolhidos aleatoriamente entre os temas cadastrados; o tema atual é excluído do próximo sorteio.
- Respostas: 120 segundos (2:00). Poderes: até 20 segundos; se todos os jogadores que poderiam agir já gastaram o poder, essa etapa é pulada imediatamente. Resumo dos poderes: 10 segundos ou avanço pelo host.
- Antes de cada rodada, selecione um dos cinco temas e use “Confirmar voto”. As escolhas e contagens dos outros jogadores ficam ocultas. Enquanto a votação estiver aberta, “Editar voto” retira sua confirmação; escolha novamente e confirme para participar da decisão. A rodada começa quando todos os jogadores conectados confirmam. O mais votado vence; empates são sorteados entre os empatados.
- Cada letra é sorteada independentemente para cada jogador. Todos devem confirmar a tela de instruções antes da partida.
- Na revisão, é possível curtir respostas de outras pessoas. O resultado final mostra as rodadas, pontos das respostas, curtidas e contribuição individual dos poderes.
- Cada jogador pode usar um poder por tema. Subidas e descidas se anulam antes de aplicar os limites S/F.
- O host pode remover jogadores no lobby. Ao desconectar, o participante conectado mais antigo assume.

## Retorno à sala

O navegador salva uma credencial privada de sessão, a última tela e o rascunho. Ao perder a conexão, mantém a tela aberta e tenta reconectar automaticamente. Ao voltar de outra aba, de um período em segundo plano ou após atualizar/reabrir a página, recupera o mesmo jogador, sem duplicar sua vaga. O rascunho é recuperado apenas na mesma rodada e no mesmo tema; trocar o tema limpa o texto.

Durante a digitação, o rascunho também é enviado de forma privada ao servidor, identificado pela rodada e pela revisão. Quando os 120 segundos terminam, a última versão recebida é usada mesmo sem confirmação; somente um texto vazio vira “sem resposta”. Confirmar continua sendo necessário para encerrar a etapa antes do prazo.

O servidor preserva jogadores desconectados no lobby e valida a credencial no retorno. Jogadores removidos pelo host não podem recuperar a sessão removida. Se outro jogador assumiu como host, ele mantém essa função quando o host anterior retorna.

As salas continuam armazenadas na memória do processo. Reiniciar ou republicar o servidor encerra as salas existentes; persistência entre reinícios exige armazenamento durável no servidor. Os cronômetros da partida continuam correndo durante a ausência.

## Imagem do tabuleiro

A tela está preparada para carregar `static/board.png`, com o tema da vez exibido como texto dinâmico. Enquanto esse arquivo não estiver disponível, apresenta um tabuleiro HTML com as seis letras e legendas. A imagem original ainda precisa ser adicionada: o download não pôde ser concluído no ambiente de edição.

## Verificação

Com Go instalado:

```bash
gofmt -w main.go game/room.go game/room_test.go game/session.go game/session_test.go
go test ./...
go vet ./...
```

Os testes em `game/room_test.go` cobrem votação, tempos, cancelamento dos poderes, extremos S/F, troca de host, remoção e o fluxo de três rodadas.

O teste de interface foi executado com Playwright e Chrome. Para repetir, disponibilize `playwright` no Node e execute:

```bash
node tests/interface.cjs
node tests/reconnect.cjs
```

Use `CHROME_PATH` para indicar um Chrome local, ou instale o Chromium do Playwright. O teste verifica rascunho e cursor, cores, seis rankings, plaquinhas, poderes, notas e layout móvel.

O teste de reconexão usa um servidor WebSocket simulado no navegador para verificar a repetição automática, o reaproveitamento da credencial, o retorno à sala após recarregar, a restauração do rascunho e a expiração da sessão. Os testes Go de sessão validam a preservação do jogador, o sigilo da credencial, os 120 segundos e a invalidação após remoção.

## Deploy no Render

1. Crie um novo Web Service no Render conectando este repositório.
2. Configure:
   - **Build Command:** `go build -o tierup .`
   - **Start Command:** `./tierup`
3. Health Check Path: `/healthz`

O Render define automaticamente a variável `PORT`.

<!-- Teste: PR sem deploy -->
