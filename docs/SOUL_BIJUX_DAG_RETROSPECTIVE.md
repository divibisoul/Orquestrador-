# Bijux DAG — recuperação funcional do planejamento Octacore

**Estado:** implementação candidata local e testes reais, sem deploy ou publicação.
A revisão histórica `f0f5f56b49f380196918c4c6910b725b2b30ab7d`, Gitlink
`integrations/external/bijux-dag-runtime` do [PR #160](https://github.com/divibisoul/Orquestrador-/pull/160),
foi restaurada no candidato N07 (não na main), com URL original https://github.com/bijux/bijux-core.git,
versão 0.4.1 do projeto, licença Apache 2.0. A fonte upstream está intacta. O binário
local foi compilado com Rust 1.94.1, bridge Cargo.lock versionado separadamente;
o repositório original preserva o próprio lock. O bridge chama diretamente
`bijux_dag_core::prelude::parse_graph_strict` e
`lower_graph_to_execution_plan`, só modo const/materialização de topologia;
não chama engine de execução nem shell. Hash do binário usado:
`6c8f68485e0c4156feb74680c384dfdbd1db9cee418f04788811a5ec6b8c3b7f`.

## Relação funcional e expansão genealógica

O Octacore de N07 já possui executor, regras de prioridade, admissão, barreiras,
limites de processamento, roteamento Mesh e integração com SARA. A auditoria
comparativa observou que uma dependência cíclica podia ser detectada **depois**
de executar uma tarefa independente do lote. A capacidade recuperada é
prevalidação determinística do grafo, anterior a qualquer admissão do lote,
por afinidade com o planejador Bijux. Não substitui o Octacore nem cria outro
orquestrador.

- F-BIJUX-01: função, identidade, genealogia e autonomia dos executores.
  Geração dos nós pelo Octacore (fonte), sustentação do contrato de
  dependências (Bijux), transformação verificada em decisão de admissão e
  fruto de computação (Octacore), observável por SARA.
- P-BIJUX-01: reciprocidade entre projeção concreta e retorno verificável,
  com fechamento do grafo antes do efeito. O operador ativa o recurso de
  maneira explícita, sem alterar silenciosamente a execução anterior.
- L-BIJUX-01: cobertura exata por nó e dependência, sem ciclos, duplicação de
  identidade ou relação inexistente; correspondência verificada tanto pela
  biblioteca nativa quanto pelo consumidor Go. A prova não é autorização
  de usuário, validação do conteúdo do job, prova de sucesso ou garantia
  de que dependentes só rodam após sucesso (a semântica anterior de barreira
  terminal continua preservada).
- R-BIJUX-01: projetar apenas nós opacos e arestas derivadas das barreiras.
  Não exportar payload, credenciais, identidade real do job, código ou
  comandos. Permitir máximo de 128 jobs, 2 MB no fio, 4 preflights em
  concorrência e prazo de 3 s. Invocar binário local explicitamente
  configurado com hash conferido, sem shell, sem herdar ambiente.
  Preflight ativo e falho rejeita lote inteiro antes de admissão.
- R-BIJUX-02: devolver pin, hash do binário, impressões digitais
  determinísticas do grafo e planejador, nó e escopo da prova associado
  ao recibo real de cada job. O resultado Vagus já existente leva a prova
  no próprio objeto Result **antes** de transmitir a SARA. Contadores de
  aceitação e rejeição são observáveis no health local e não são duráveis.
- Fruto e retorno JACÓ-RETRO-01: regressão retrospectiva do degrau Octacore;
  resultado anterior revelou possibilidade de efeito parcial antes da
  descoberta de ciclo. Nova verificação abre a possibilidade de bloquear
  essa configuração antes dos efeitos. CC×CC examina a projeção e a prova;
  RO×RO testa prevenção em vez de mera declaração; CC×RO transforma
  resultado em regra de admissão; RO×CC reabre se há divergência entre
  grafo, vínculos e fruto. Preserva planos anteriores no escopo próprio.

## Como verificar e ativar sem substituir o sistema

No candidato isolado, materializar o Gitlink exato:
```sh
git submodule update --init integrations/external/bijux-dag-runtime
git -C integrations/external/bijux-dag-runtime rev-parse HEAD
cargo build --locked --manifest-path integrations/bijux-preflight/Cargo.toml
```
Definir somente no ambiente autorizado do N07
`N07_BIJUX_PREFLIGHT_BIN` (arquivo executável local, caminho absoluto
controlado pelo operador), `N07_BIJUX_PREFLIGHT_SHA256` (SHA256 do
binário verificado). Sem ambas as variáveis, modo anterior preservado;
configuração incompleta ou binário ausente/inválido falha no startup.
Proteger arquivo/diretório contra gravação não autorizada; hash não é
assinatura de distribuição e controle do host continua sendo necessário.
Desativação reversível retirando as variáveis e reiniciando a própria
instância autorizada. N07 padrão continua Go 1.25, build NATS opcional
permanece compatível.

## Evidência comparada (processos reais locais)

- Baseline N07 anterior (a8d01d2e) com mesmo lote de três jobs, dois com
  dependência em ciclo e um independente: HTTP 200, job independente
  executado de fato na CPU, dois eventos reais no Vagus SARA
  (submit/result), dois jobs em BARRIER_DEADLOCK.
- Candidato com preflight: HTTP 400 para o mesmo lote inteiro, três
  BIJUX_PREFLIGHT_REJECTED e **zero eventos de execução de lote inválido**
  na SARA. Também rejeita barreira sem produtor.
- Caso válido: duas execuções de lote encadeado, quatro operações
  identity reais CPU-0, todos com saída [1,2,3] e mesmo fingerprint
  estrutural para o mesmo grafo. Observador de teste conectado à SARA
  real registrou quatro eventos gpu.submit e quatro gpu.result; cada
  resultado carregou a prova nativa idêntica ao retorno HTTP.
- A biblioteca original também planejou o fixture diamond com ordem a,b,c,d
  e as dependências próprias, sem executar nós.
- Limites: fingerprints descrevem a topologia projetada por posição,
  não conteúdo de payload nem autorização; a aplicação não converte
  os nós const do grafo em ações; o algoritmo de execução existente
  preserva prioridades e paralelismo. Recebimento pela SARA testado
  localmente, persistência desse recibo específico em banco não demonstrada.
  Reconstrução de dependências cognitivas N06/N07 e outras superfícies,
  validação semântica de sucesso de predecessores, custo/latência sob
  carga, integração NATS combinada em produção, resiliência e operação
  distribuída permanecem a investigar. Não é SOUL inteiro operacional.
