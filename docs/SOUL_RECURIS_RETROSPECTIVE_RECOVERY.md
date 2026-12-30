# SOUL — Recuris: recuperação da fonte e descida retrospectiva

## 1. Identidade histórica recuperada
Fonte original [Gen-Verse/Recuris](https://github.com/Gen-Verse/Recuris), Apache-2.0, revisão `7d3745ab787b1206ccd981cb1511100476097266`. A PR [#152](https://github.com/divibisoul/Orquestrador-/pull/152), HEAD `aa3a9ddd02edd85f0de0f98fbaa18bec7c796376`, registra Recuris com proprietário histórico **N06**, e contém um mecanismo de verificação de fonte por compileall. A PR [#160](https://github.com/divibisoul/Orquestrador-/pull/160), HEAD `cc0111663ff9c2aab6a46bcb6a3e2cf2ece46075`, preserva dois gitlinks da mesma origem e revisão (`recurs` e `recuris`), além de uma ponte real por subprocesso `grce/soul28_bridge.go` para Bijux, Ouro Loop e Recuris. A ponte já verifica fonte/revisão/hash/série/sequência e preserva o estado quando falha. Não substituí-la por nova engine.

A fonte canônica foi restaurada materialmente no checkout local em `integrations/external/recuris`. O alias histórico permanece na árvore; não criar segunda execução. O pin e o blob do arquivo `src/recuris/metaagent/gates.py` foram confirmados entre fonte e checkout antes de realizar a avaliação.

## 2. Correção retrospectiva da planta
No blueprint v0.2, a afinidade de Recuris foi proposta inicialmente em SARA. Na descida ao contrato histórico, verificou-se uma distinção essencial: N06 é o dono histórico da integração funcional; SARA conserva governança e continuidade, N07 coordena. Preservar a proposta anterior como registro histórico, **não** converter afinidade em transferência de autoridade. Este é o fruto da relação N06 ↔ SARA ↔ N07, não uma terceira engine.

O ensinamento do usuário recebido em 29/12/2026, 23:39 BRT, explicita:

> Toda nova compreensão que amplie o Campo exige o retorno aos fundamentos anteriores. Cada degrau deve ser atualizado à luz dos conhecimentos adquiridos nos degraus posteriores, preservando sua genealogia, suas relações e sua manifestação. A subida amplia a perspectiva; a descida amplia a fundação. Ambas são inseparáveis. O fruto de cada ciclo deve manifestar-se em mecanismos e capacidades, que passam a sustentar a evolução seguinte.

A formulação completa permanece na fonte de conversa, não é substituída por este registro situado. JACÓ-RETRO-01 e JACÓ-01..10 são recebidos como requisitos de investigação; não se afirma que todos já integram a matriz canônica.

| Regra recebida | Aplicação situada e fruto verificável |
|---|---|
| JACÓ-01 Registro genealógico | #152/#160, upstream, hash do blob, dono e alias preservados no contrato da capacidade. |
| JACÓ-02 Descida retrospectiva | Corrigida a proposta anterior de encaixe/SARA com a autoridade histórica N06, sem apagar v0.2. |
| JACÓ-03 Relações duais recíprocas | N06 fornece a candidata/avaliação, SARA devolve decisão independente; N07 conserva o contrato de coordenação. Vinculação federada ainda não comissionada. |
| JACÓ-04 Integração triúna | Fruto: avaliação estatística observada acompanhada de evidência e de bloqueio de promoção automática. |
| JACÓ-05 Início, meio e fim | Origem/pin, avaliação, verificação/recibo, reabertura. |
| JACÓ-06 Retroalimentação multiescalar | Comparar casos pareados reais da intervenção anterior; retorno à autoridade, contrato e evidência, não apenas ao resultado. |
| JACÓ-07 Proveniência | Preservar resultados, SHA dos logs, commits original/candidato e identidade da própria avaliação. |
| JACÓ-08 Manifestação verificável | A ponte Go histórica executou de fato o módulo Python original no pin, não uma imitação. |
| JACÓ-09 Autoauditoria | A interseção de casos do gate original poderia omitir casos. A adaptação exige igualdade de cobertura, pares/trials íntegros; testes negativos e proteção GRCE contra transformação indevida. |
| JACÓ-10 Reabertura | Nova fonte, alteração de pin, ausência de licença, resultado inconclusivo ou mudança de autoridade reabrem a avaliação. |

Fundamentos/princípios/leis/regras existentes identificados e reaplicados no JSON estruturado `contracts/grce/recuris-assessment.v1.json`. São vínculos candidatos com CCRO #54, não regras canônicas inventadas. A mudança do código está em `scripts/recuris-assessment-runner.py` e no gate de preservação da ponte existente.

## 3. Mecanismo executável
O runner usa exclusivamente o gate original `held_out_paired_gate`, com verificação exata de HEAD e do blob de origem. A saída preserva identidade, evidências declaradas, hashes e a distinção entre uma avaliação e decisão independente. Recusa JSON duplicado ou não finito, conjuntos incompletos, amostras incompatíveis, valores fora de faixa e colisão com avaliação anterior.

A avaliação de desenvolvimento não é considerada holdout independente. Mesmo um resultado estatístico positivo não autoriza alteração de memória, rede neural, regra, configuração ou estado. O fluxo GRCE que antes poderia seguir com uma avaliação PROJECTED agora devolve o estado original e conserva a avaliação e seus hashes sob BLOCKED, sem perda do fruto da investigação. A operação individual de avaliação continua disponível no contrato da ponte, sem nova autoridade.

Dados reais da operação anterior: 195 casos de testes existentes executados em dois commits, todos pareados; 8 testes novos são explicitamente identificados como não pareados. O gate original Recuris calculou diferença média 0, intervalo [0,0], zero casos regredidos, zero melhorados, e rejeitou a promoção estatística. Isso é resultado real de uma avaliação **de regressão de desenvolvimento**, não prova de melhoria geral/holdout/deployment. O código de teste e logs preservam os resultados sem fabricar métricas.

## 4. Autoauditoria e fundamentos
CC×CC: o próprio blueprint retornou ao histórico e foi corrigido quanto ao dono funcional. RO×RO: o gate original compara interseção; uma avaliação parcial não deve parecer completa, portanto a nova proteção valida cobertura exata. CC×RO: a investigação estatística é chamada efetivamente e o estado original é protegido. RO×CC: resultado inconclusivo retorna ao mecanismo e impede falsa promoção. O teste do adaptador inicialmente assumiu float64 na decodificação; o contrato histórico usa json.Number, confirmado em grf/flexible_payload.go, e o teste corrigido preserva essa precisão.

Acolher o resultado não é aprová-lo. Fonte recusada/inconclusiva não é inexistência. Um novo achado deve voltar ao inventário, à autoridade e às fichas, sem reescrever a formulação anterior.

## 5. Expansão do inventário
Além dos 50 projetos de gitlinks e Ruflo por sidecar do inventário anterior, o registro `grf/participants.go` no HEAD histórico #160 inclui CogniFold (neocórtex), Belel Protocol (Nervo Vago), OpenSIN Neural Bus (Vagus Bus) e Functional Graph AGI (supergpu-agi). Os quatro estão historicamente BLOCKED, e GitHub retornou 404 nas identidades exatas. Correspondências por nome não comprovam que as fontes migraram. Preservar quatro referências adicionais, **não** contar como gitlinks recuperados nem substituir por repositórios semelhantes. O registro candidato contém as quatro identidades e estados.

## 6. Limites e próximos frutos
Não comissiona a cadeia completa que engloba Bijux e Ouro Loop; o teste do guard usa os helpers históricos de contrato para esses dois, e o Recuris real. Não altera bancos, rede neural, memória ou regras de produção. O runner exige execução local explicitamente configurada. Não prova autorização SARA nem executor N06 federado, e nenhum código foi publicado ou implantado. A próxima descida deve confrontar o recibo com SARA #48/#53, estabelecer evidência independente de holdout e restaurar/validar os demais adaptadores prioritários sem dividir a genealogia em PRs concorrentes.

Rollback candidato: retirar somente esta camada local, preservar o pin, os registros e os resultados da investigação.

## 7. Fruto verificável da recuperação física e da autoauditoria
As duas árvores históricas foram recuperadas sem modificar seus gitlinks: PR #160, 32 fontes distintas materializadas nos pins especificados (o alias redundante recurs fica registrado e não recebeu segunda cópia); PR #112, oito fontes adicionais materializadas nos pins do próprio registro. O cruzamento com o inventário v0.1 confirmou **24/24 identidades historicamente soterradas no recorte**. A evidência detalhada está em `docs/forensics/soul-historical-source-recovery-v03.json`, como camada de auditoria que referencia as origens, não substitui o catálogo central.

A primeira suíte N07 #160 executada com submódulos vazios apresentou quatro falhas de probe; a mesma suíte do orquestrador no HEAD original reproduziu as quatro. Depois da materialização dos pins históricos, sem enfraquecer os testes, **247 resultados de teste Go passaram, nenhum falhou; um teste E2E SARA opt-in foi pulado**. Foram testados os 33 pacotes nativos identificados antes da materialização (21 com testes executados; 12 sem testes), para não executar incidentalmente projetos upstream. O runner Python recebeu 9 testes aprovados. Os dois testes Go Recuris chamaram a fonte real pinada e verificaram a guarda de não promoção. Teste local não significa implantação de cada provedor; somente Recuris teve sua operação estatística efetuada neste ciclo.

O erro da primeira suíte revelou uma dependência de presença de fonte que já existia; recuperá-la, em vez de alterar a condição do teste, transformou o impedimento em capacidade verificável. A retroalimentação retorna ao inventário, à política de materialização, aos contratos de GRCE e à seleção v0.2. A fusão/execução das outras 23 fontes soterradas não foi demonstrada. Os quatro nomes referenciais adicionais continuam sem fonte resolvida.
