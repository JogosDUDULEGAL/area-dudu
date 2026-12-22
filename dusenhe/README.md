# Dusenhe

Jogo de desenho de memória para grupos a partir de 2 participantes, com três rodadas de 180 segundos. A categoria é escolhida pelo anfitrião. Uma maioria absoluta pode trocar o personagem; isso limpa as telas e reinicia o tempo. Todos prontos também encerram o desenho antes do prazo.

Depois de cinco segundos de revelação, cada desenho é avaliado pelos outros participantes, de uma a cinco estrelas. As notas individuais não são enviadas aos clientes. O ranking final usa a média das três médias recebidas por cada artista. Quem sai deixa de ser um avaliador necessário; uma desconexão oferece 90 segundos para voltar antes de remover o participante. Com menos de dois participantes, a sala retorna à espera.

## Referências

`characters.json` contém 38 personagens com categoria, imagem local, artigo de origem e URL original da imagem. As referências são imagens dos personagens, não imagens geradas. Os links de origem ficam preservados no catálogo de referências. As imagens permanecem sujeitas aos direitos dos respectivos titulares; os links de origem identificam os arquivos e suas condições de uso. O importador `scripts/import_dusenhe.cjs` permite atualizar essa coleção, respeitando intervalos entre requisições.

As referências e os desenhos alheios são omitidos do estado enviado durante o desenho. As salas e as artes ficam em memória no servidor; uma reinicialização encerra partidas em andamento. O navegador guarda a sessão e o rascunho local para reconexão. A prancheta mantém seu DOM entre atualizações da sala.

## Verificação

`go test ./... -short` verifica o fluxo, as permissões, os dados privados, as médias, a rejeição de notas zero, as saídas e a integridade das referências. Com o servidor local aberto, `node scripts/test_dusenhe_ui.cjs` executa uma partida completa entre computador e celular usando Playwright instalado em `.ui-test/node_modules`.
