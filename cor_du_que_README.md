# Cor Du Que?

Adaptação online independente de Hues and Cues, com identidade visual e paleta próprias. Rota `/cor-du-que`, WebSocket `/cor-du-que/ws`. O tabuleiro usa 16 linhas e 30 colunas; a cor de cada casa é determinística em todos os navegadores.

Regras consultadas: https://www.rulespal.com/hues-and-cues/rulebook e https://officialgamerules.org/wp-content/uploads/2025/02/Hues-and-cues-rulebook.pdf (consultadas em 17/12/2026). Inclui quatro opções secretas, dicas de uma e até duas palavras, duas etapas de palpites simultâneos, uma confirmação por participante em cada etapa, opção de passar a segunda dica, pontuação por distância de Chebyshev 3/2/1, bônus da guia dobrado com três participantes e desempate pela guia mais recente. Cada participante dá dicas duas vezes com 3–6 jogadores, uma vez com 7–15. A primeira guia é o anfitrião, uma adaptação do critério presencial da roupa mais colorida.

O servidor valida permissões, etapas, coordenadas, confirmação individual e pontuação. Cores básicas, números e dicas repetidas são recusados; as restrições semânticas (por exemplo, não usar objetos presentes no ambiente) também dependem dos participantes. A cor secreta e as opções não são enviadas aos outros jogadores antes da revelação.

Salas ficam em memória. A sessão permite reconectar; uma desconexão tem 90 segundos de tolerância. Quando alguém sai ou é removido, a partida volta à espera para reorganizar o grupo. Números pessoais de 0 a 99 são escolhidos na sala; as cores pastel são atribuídas aleatoriamente. O limite de 15 participantes é validado ao iniciar. Pessoas diferentes podem escolher a mesma casa, mas o segundo palpite de uma pessoa deve ser diferente do primeiro. Não há cronômetro nas etapas. O celular possui visão geral para navegar, ampliação de casas e confirmação explícita do palpite.

Verificação: `go test ./... -short`; com o servidor aberto e Playwright em `.ui-test/node_modules`, `node scripts/test_cor_ui.cjs`.
