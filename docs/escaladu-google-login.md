# Login Google e edição dos catálogos

O login é exigido apenas para criar e editar catálogos personalizados. Jogar continua sem exigir conta. A identidade do proprietário é o identificador estável da conta Google, não o nome público nem um e-mail informado em formulário.

## Configuração no Google e no Render

1. No Google Cloud Console, configure a tela de consentimento e um cliente OAuth do tipo **Aplicativo da Web**.
2. Cadastre como URI de redirecionamento autorizado a URL pública do projeto seguida de `/escaladu/auth/callback`.
3. Nas variáveis de ambiente do serviço, configure `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` e `GOOGLE_REDIRECT_URI` (a mesma URL exata do passo anterior).
4. Reinicie ou publique o serviço. Se o aplicativo Google estiver em modo de testes, cadastre os e-mails dos usuários de teste na tela de consentimento.

Não coloque o Client Secret no código nem nos arquivos públicos. Sem as três variáveis, o jogo continua disponível e o botão de Login Google informa indisponibilidade.

Fluxo: código de autorização com PKCE, estado vinculado ao navegador e nonce; validação do ID token pelas bibliotecas OAuth/OpenID Connect, incluindo emissor, público, assinatura, validade e e-mail verificado. A sessão usa cookie HttpOnly e Secure em HTTPS. Não há cadastro de senhas locais.

## Persistência e catálogos antigos

Os arquivos `escaladu-custom.json` e `escaladu-accounts.json` ficam em `ESCALADU_DATA_DIR` (padrão `data`). Use um volume persistente para conservá-los em novas publicações. Sessões de login ficam na memória: após um reinício, basta entrar com Google novamente; a propriedade dos catálogos permanece.

Os catálogos anteriores não registravam o criador. Eles continuam públicos para jogar, mas não aceitam edição até que um administrador vincule o proprietário correto. O script `scripts/assign_escaladu_owner.cjs` faz esse vínculo explícito após a primeira entrada do criador com Google. Ele não usa o nome da sala para tentar descobrir o dono.

Referência do provedor: https://developers.google.com/identity/openid-connect/openid-connect
