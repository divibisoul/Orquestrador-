# Recuperação genealógica NATS: recibo transversal do Vagus

**Estado: candidato local cumulativo, sem implantação remota.** Fonte histórica recuperada de [PR #160](https://github.com/divibisoul/Orquestrador-/pull/160) e #152, ambos com o Gitlink `integrations/external/nats-go` apontando para `f90b0a9f9df8f42a634a4f5351df1594dada4184`. A revisão corresponde ao módulo oficial `v1.54.1-0.20261006122121-f90b0a9f9df8`, sem substituição por outra versão. 186 arquivos Go compartilhados com a revisão Git recuperada foram comparados byte a byte, sem divergências. Licença Apache 2.0, conforme a fonte original.

A operação optativa é aditiva ao N07 em 3dec50fa5d02456278eaa3cbdbf4a60487af542d. N07 gera um evento Vagus, SARA continua único dono da aceitação e registro interno, e o NATS JetStream recebe metadados correlacionados do retorno HTTP. O broker não controla Octacore, HortaCore, Mesh nem SARA. Não se cria outro Vagus ou uma segunda autoridade. O recibo de aceitação HTTP não equivale a prova de execução por todos os módulos, persistência de SARA ou reconhecimento por consumidor.

## Fundamento → princípio → lei → regra → manifestação → retorno

- F-NATS-01: identidade e genealogia do evento, continuidade da fonte e autoridade.
- P-NATS-01: geração do evento (N07), sustentação/aceitação (Vagus SARA), transformação do fruto em recibo observável (NATS); as três funções preservam suas responsabilidades distintas e se relacionam reciprocamente.
- L-NATS-01: igualdade entre message_id, event_id, correlation_id, source, target, type, operação do retorno e cabeçalho de correlação. Nenhuma observação pode declarar aceitação de uma relação diferente.
- R-NATS-01: somente após HTTP aceito e identidade verificada, transportar metadados sem payload; prazo de até dois segundos, tamanho até 8192 bytes, tópico fixo, autenticação obrigatória, loopback explícito, sem reconexão automática ou tentativa repetida de SARA. O recibo é opcional de configuração. Sem configuração, o caminho anterior permanece inalterado.
- L-NATS-02: o armazenamento do broker não prova a ação do consumidor ou o efeito do sistema e não pode ser confundido com o armazenamento canônico de SARA.
- R-NATS-02: exigir ACK com nome e sequência do stream esperados; deduplicação pelo hash do recibo dentro da janela configurada, sem promessa de exatamente uma vez fora dessa janela. Falha ou pressão do transporte fica UNCONFIRMED, não produz repetição do efeito nem muda o resultado HTTP aceito. IDENTITY_UNVERIFIED impede publicar um recibo falso.
- Manifestação: teste nativo com N07 (Octacore signal throttle), SARA HTTP real, NATS server 2.14.0, consumidor real JetStream, ACK de consumidor, replay do mesmo recibo excluído, novo recibo recusado por stream cheio sem desfazer resultado N07, reinício de broker recupera sequência e mesma identidade; autenticação anônima recusada. Testes de contrato de erro e identidade separados.
- Retorno JACÓ-RETRO-01: a recuperação da fonte histórica acrescenta ao degrau anterior de Mesh o estado independente da observação e armazenamento do recibo. O Vagus original não foi substituído. CC×CC examina contrato e evidência; RO×RO verifica que falha do observador não altera a autoridade; CC×RO transforma a correlação em teste e condição da regra; RO×CC reabre a análise quando a identidade ou efeito não é demonstrado. No ciclo triúno, início = evento, meio = aceitação e transporte, fim = recibo consumido/retornado e persistência delimitada. Altura = composição N07/SARA/broker; comprimento = cadeia de ida e retorno; profundidade = dados/identidades, dependências e limites; passado = pins e versões preservados, presente = transação local, futuro = reabertura dos limites.

## Ativação local explícita, reversível

O build normal usa o go.mod original (Go 1.25) e não importa NATS. A dependência histórica requer Go 1.26, por isso o build optativo usa go.nats.mod e go.nats.sum, sem atualizar silenciosamente o compilador da linha padrão.

Com Go 1.26 instalado, executar:
```sh
go test -modfile=go.nats.mod -tags=natsreceipt ./...
go build -modfile=go.nats.mod -tags=natsreceipt ./cmd/nexus
```

Em ambiente de teste autorizado, provisionar externamente o stream JetStream `SOUL_VAGUS_RECEIPTS` no subject `soul.n07.vagus.receipt` com armazenamento, capacidade, retenção, janela de duplicidade e permissões explicitamente delimitados. O aplicativo nunca cria esse stream. Credencial N07 deve publicar somente nesse subject e receber apenas respostas próprias; consumidor distinto e autenticado. Variáveis `N07_VAGUS_NATS_URL` (IP loopback e porta), `N07_VAGUS_NATS_USER`, `N07_VAGUS_NATS_PASSWORD`, além das já existentes de SARA; não incluir segredos em arquivos compartilhados. Sem URL, feature fica desativada; URL em build padrão falha claramente. URL não loopback é rejeitada.

## Limites e reabertura

O teste local usa armazenamento de arquivo, um recibo, 1 MiB, retenção de uma hora e janela de deduplicação de um minuto; não é configuração recomendada universal. O reinício do broker comprova persistência desse recibo, não recuperação do consumidor N07 após desconexão nem durabilidade de todo o Vagus. Avaliar reconexão com identidade, ordem concorrente, segurança distribuída (TLS, credenciais por produtor e consumidor), limites de pressão e persistência de SARA antes de produção. Não há retries automáticos nesta manifestação. A ausência de mecanismo de reconexão não significa impossibilidade; é próximo degrau a investigar por evidência. O recebimento pelo consumidor ocorre no teste real, não por consumidor produtivo. Reverter desligando a opção ou usando build padrão; preservar fonte, registros e fronte paralela.

## Ampliação federada de 2026-12-30 — retorno ao N07 atual e à SARA

Predecessor remoto N07 PR #194, commit `1519488435612f56bce49218c35ca0147bda2b41`, árvore `bc3261f2ea1dc21b75dd57a95bb4aae08ea581d8`. Fonte local de recuperação `a8d01d2e0aa4ea670b205f0a1adcaee1aadc75bb`. As duas sobreposições reais em `backend/sara_proxy.go` e `cmd/nexus/main.go` foram reconciliadas com o modo Mesh existente, sem substituição de código da frente atual. O observador é configurado depois do roteamento SARA: pode observar o retorno verificado via N01 sem URL/token direto de SARA. O modo padrão continua sem NATS. Teste adicional cobre contrato active, uma única chamada e ausência de fallback direto.

Provas locais executadas:
- Testes de recepção do observador inicialmente não compilavam no predecessor (capacidade ausente); após recuperação, os três testes reais do código Go passaram.
- Suíte Go padrão inicialmente encontrou a fonte Ray pinada ausente. A fonte exata `9b6495fc965c3a231417854bb8cfe8a8fdf0d305` foi recuperada de outro checkout, sem alterar gitlink ou lógica de teste. Suite padrão e suite opt-in NATS passaram.
- Execução nativa separada: SARA PR #55 (tree `3da7b23a7c373192ec9794825923ca451c384c84`), N01 PR #114 (tree `f95317f90a6ead09daf5bf363de39911d80d11bb`) e N07 candidato foram inicializados em processos descartáveis. N07 operou em modo active, sem variáveis SARA_SERVICE_URL/TOKEN no processo. N01 registrou dois retornos `sara.vagus.publish@1.0.0` com `UPSTREAM_CORRELATION_VERIFIED` e a identidade N07→N01→SARA. A operação real OctaCore throttle produziu recibo JetStream nativo, consumidor confirmado, repetição idêntica rejeitada dentro da janela, segundo recibo recusado por capacidade (UNCONFIRMED, sem desfazer a operação) e leitura da identidade após reinício do broker. Nenhuma execução de modelo, serviço pago, deploy ou prova de efeito do consumidor produtivo.
- FPLR: a continuidade causal do registro e do recibo (fundamento) exige preservação dos papéis e identidade (princípio); retorno Mesh autenticado, identidade do evento e ACK do broker são evidências diferentes (invariante); observar, não reexecutar automaticamente na falha (regra). A própria evidência é limitada pelo escopo e devolvida para revisão. NATS complementa a malha; não se torna autoridade nova.

Permanece NÃO DEMONSTRADO: persistência transacional do estado e evento em SARA, reentrega após falha além da janela do broker, consumo semântico e ACK durável de todos os núcleos, integração recíproca Matriz ↔ aprendizado e produção. Reabertura: cada condição e teste de falha, antes da ampliação. Rollback: opção desabilitada, build padrão; sem alterar main.
