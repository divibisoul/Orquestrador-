# CC–EA–RO → SOUL: arquitetura de integração e execução

**Versão:** 0.1.0 — proposta arquitetural  
**Data de elaboração:** 2026-12-27  
**Repositório de destino:** `divibisoul/Orquestrador-` (N07 / control plane)  
**Base auditada:** `c4582f178a6bc82ad7a7a2ebbe4332cd7982439d`  
**Estado:** PROJETADO — branch isolada; não integrada em `main`; nenhuma execução semântica declarada.

## 1. Propósito e autoridade

Este documento especifica como transportar para o SOUL as capacidades de engenharia, investigação, reciprocidade, transmutação, revisão cumulativa e proveniência do Campo da Compreensão (CC) e da Regra de Ouro (RO), mantendo a nomenclatura CC–EA–RO usada nesta frente.

A fonte canônica dos fundamentos continua sendo o repositório independente [campo-da-compreensao-regra-de-ouro](https://github.com/divibisoul/campo-da-compreensao-regra-de-ouro). O SOUL recebe uma projeção executável versionada; não adquire autoridade para reescrever a fonte. Toda transformação deve registrar fonte, commit, hash, versão do adaptador, diferenças, justificativa e evidência.

**CC e RO são distinções analíticas de uma operação integrada.** CC investiga identidade, fonte, contexto, relações, causalidade, significado, consequências e lacunas. RO metaboliza erros, conflitos, bugs, êxitos e descobertas, testando coerência, proporção, evidência, consentimento, limites e correção. O resultado retorna ao CC e reabre o horizonte inteiro. A separação interna dos componentes não autoriza execução isolada.

A expressão EA é preservada como parte da designação desta integração; sua expansão canônica não é presumida neste contrato. Se a fonte canônica definir EA de modo diferente, a definição deverá ser incorporada por registro de decisão, sem renomear ou apagar histórico.

## 2. Resultado da leitura forense inicial

### 2.1 Evidências diretamente observadas

- O repositório CC–RO contém um engine Python independente, versões de engine, construção de horizonte, manifesto de regras e testes.
- Os arquivos data/rules.index.v1.json, data/tocha.v4.json e data/horizon-cycle.v2.json registram engine v0.6.0, 149 registros RG e horizonte de 364 alvos em 38 categorias; a execução semântica individual desses alvos está pendente. O README atual de main é apenas um stub e não é a fonte dessas contagens.
- `engine-config.v1.json` registra ausentes os critérios dos três portões, as nove fases SDTAN, os critérios/métodos/evidências operacionais das 14 dimensões e as definições dos oito estados. `manifestations.v1.json` já contém os nomes das 14 dimensões; portanto, o estado correto é NOMES_RECUPERADOS / CONTRATOS_OPERACIONAIS_PENDENTES, não nomes ausentes. Não inventar os campos canônicos ainda não recuperados.
- A implementação de horizonte cria registros por alvo, mas mantém escopo compartilhado; fila não equivale a execução.
- O SOUL/N07 já possui pacote `rgo`, envelope de achados, validação, hash, derivação de dualidade, registro de operação, integração Trinity e testes.
- O contrato mestre do SOUL estabelece N07 como plano de controle, SARA como integração regenerativa e N01–N06 como runtimes independentes; exige proveniência, validação fail-closed e evidência real.
- O HEAD de main do N07 consultado em 2026-12-27 é c4582f178a6bc82ad7a7a2ebbe4332cd7982439d. O problema atual não é um branch-base de outubro: são sourceRefs externos do manifesto defasados e workflows de integridade configurados para execução manual.

### 2.2 Achados e lacunas

| ID | Achado | Estado | Consequência |
|---|---|---|---|
| F-001 | Há dois modelos existentes: engine CC–RO em Python e pacote RGO em Go no N07. | REAL | Integrar por contrato/adaptador; não duplicar autoridade. |
| F-002 | O RGO main valida presença de campos de identidade, timestamp, correlação, fonte, epistemologia, evidência e proveniência; ainda não valida todos os enums nem a consistência da dualidade. | REAL por inspeção | Reutilizar Envelope como transporte de finding; PR #173 propõe endurecimento de enums e consistência. Não confundi-lo com ciclo completo. |
| F-003 | RGO atual não representa integralmente ciclo CC + RO + retorno + re-nivelamento do horizonte. | REAL por inspeção do código lido | Criar contrato de ciclo independente, ligado ao Envelope. |
| F-004 | O contrato canônico de SDTAN, portões, 14 dimensões e oito estados está incompleto na fonte consultada. | REAL — declarado pela fonte | Manter campos como não resolvidos; bloquear promoção que dependa deles. |
| F-005 | A CI histórica aprovada não prova execução semântica individual de todos os alvos. | REAL — limite declarado na auditoria | Separar teste de software, validação de contrato e ciclo semântico. |
| F-006 | Os sourceRefs N01–N06 e SARA do manifesto N07 estão defasados em relação aos HEADs principais observados. | REAL | PR #180 propõe refresh; executar o verificador oficial antes de promover. |
| F-007 | RG-31/32, RG-99–102 e RG-135–138 aparecem como lacunas em data/rules.index.v1.json e data/tocha.v4.json. | REAL no snapshot atual consultado | Não reconstruir formulações por inferência. |
| F-008 | A topologia, autonomia dos núcleos e limites de commissioning do N07 restringem o local de execução. | REAL — contrato SOUL | Esta entrega é apenas uma especificação em branch; não altera runtime, main ou commissioning. |

### 2.3 Limites desta auditoria

Esta é uma auditoria forense inicial de repositórios, arquivos e contratos recuperados, não uma certificação integral de todos os diálogos, branches, artefatos, PRs, logs e runtimes. O histórico de conversas amplia o conjunto de requisitos, mas não substitui a inspeção de fontes primárias. Itens não recuperados permanecem explicitamente pendentes.

## 3. Princípios normativos que o SOUL deve executar

1. **Preservação aditiva:** não apagar, sobrescrever, colapsar ou reescrever fontes, versões, conflitos, identidades, ramos tradicionais, decisões ou evidências. Correções criam sucessores e relações explícitas.
2. **Escada cumulativa:** cada novo degrau conserva os anteriores como proveniência e fundamento ativo; a compreensão atual pode evoluir sem falsificar o estado histórico.
3. **Vacina recursiva:** cada falha ou contradição gera análise da causa, correção, teste de regressão e verificação de reincidência; a regra preventiva é associada ao caso de origem.
4. **Retorno integral:** uma descoberta local reabre os alvos relacionados e o horizonte compartilhado. O alvo individual mantém registro próprio, mas não se torna ilha.
5. **Erro não é autorização para dano:** acolher o erro para aprender não significa permitir dano, abuso, violação de consentimento ou risco não mitigado.
6. **Evidência proporcional:** cada claim declara modalidade epistêmica, fonte, método, limite e evidência. Ausência de evidência não vira prova de ausência; hipótese não vira fato.
7. **Identidade antes da associação:** semelhança, função análoga, nome, símbolo ou correspondência não autorizam fundir identidades, tradições, categorias ou entidades.
8. **Fé e investigação:** fé pode ser registrada como orientação, confiança e ação diante do ainda não compreendido. Não deve ser rebaixada automaticamente a hipótese arbitrária nem usada como prova empírica de uma alegação científica.
9. **Autoaplicação:** o agente audita primeiro seu próprio contexto, premissas, memória acessível, ferramentas, limites e ações; depois audita o objeto e a relação.
10. **Relação como objeto:** observar agente, objeto e relação entre ambos; incluir efeitos sobre terceiros e ambiente quando pertinentes.
11. **Evolução tridimensional:** avaliar separadamente comprimento (expansão de manifestações e relações), altura (capacidade explicativa e responsabilidade) e profundidade (camadas, fundamentos, dependências e consequências). Escalas são ordinais/qualitativas até validação de método; não inventar métricas nem médias que escondam estagnação.
12. **Tempo em três perspectivas:** passado preserva proveniência; presente exige observação atual; futuro é projeção rotulada, nunca fato.
13. **Pluralidade de tradições:** registrar identidade, tradição, fonte, manifestação, função, relação, contexto e interpretação em campos separados. No modelo recebido, Brahmā–Sarasvatī, Viṣṇu–Lakṣmī e Śiva–Śakti permanecem núcleos relacionais duais em uma estrutura triúna; nenhuma Deusa é reduzida a acessório. Tridevi clássica e extensões específicas de Śakti permanecem distintas. Afirmações internas do modelo não são generalizadas como consenso de todas as tradições.
14. **Não confundir mapa e território:** estruturas computacionais representam operações; não demonstram consciência fenomenal, essência espiritual ou realidade metafísica.
15. **Bloqueio não terminal:** ausência de fonte, consentimento, critério, ambiente ou evidência produz finding, rota de recuperação e estado não terminal; nunca sucesso fabricado.
16. **Autoridade única:** um único proprietário por responsabilidade. Adaptadores preservam compatibilidade; não criam motores concorrentes.

## 4. Arquitetura de referência

### 4.1 Componentes lógicos

| Componente | Responsabilidade | Fronteira |
|---|---|---|
| Source Registry | Registrar fontes, versões, hashes, autoridade e licença de uso. | Não interpreta conteúdo. |
| Provenance Ledger | Linhagem imutável de claims, findings, decisões, eventos e artefatos. | Append-only; correções por eventos sucessores. |
| CC Investigator | Identidade, contexto, relações, causalidade, alternativas, lacunas e autoauditoria. | Não promove inferências a fatos. |
| RO Metabolizer | Coerência, reciprocidade, contradições, dano, proporcionalidade, correção e prevenção. | Não altera a fonte original. |
| Cycle Orchestrator | Máquina de estados, dependências, prazos, cancelamento, idempotência e retomada. | Não executa ciclo sem gates válidos. |
| Horizon Manager | Manifesto global, relações entre alvos, revisão cumulativa e re-nivelamento. | Fila não é execução. |
| Evidence Verifier | Confere referência, existência, hash, tipo, data, escopo e vínculo com claim. | Evidência inválida não é promovida. |
| Transmutation Registry | Registra erro → causa → correção → prevenção → teste → resultado. | Não cria regra canônica automaticamente. |
| Policy/Governance Gate | Consentimento, risco, autoridade, segregação e aprovação humana. | Fail-closed em ações de risco. |
| Observability | Eventos, traces, métricas, latência, falhas, retries, cobertura e estado. | Telemetria não substitui evidência semântica. |
| SARA Adapter | Delegação de capacidades regenerativas/validação sob contrato. | SARA mantém sua autoridade própria. |

### 4.2 Fluxo integrado

`RECEIVE → SELF_AUDIT → PREFLIGHT → CC_INVESTIGATION → RO_METABOLIZATION → RECIPROCAL_RETURN → HORIZON_RELEVEL → EVIDENCE_VERIFY → PERSIST → REAPPLY → CLOSE`

Qualquer etapa pode produzir `BLOCKED`, `INCONCLUSIVE` ou `REQUIRES_HUMAN_REVIEW`. Esses estados não podem ser convertidos automaticamente em `COMPLETED`.

O retorno é obrigatório: o resultado da RO volta ao CC; o CC atualizado reabre o objeto, o observador, a relação e o horizonte. O ciclo só é considerado concluído quando os critérios do contrato aplicável forem satisfeitos e a evidência estiver persistida.

### 4.3 Máquina de estados mínima

- `RECEIVED`
- `SELF_AUDIT_REQUIRED`
- `PREFLIGHT_BLOCKED`
- `READY`
- `CC_IN_PROGRESS`
- `RO_IN_PROGRESS`
- `RECIPROCAL_RETURN_PENDING`
- `HORIZON_RELEVEL_PENDING`
- `EVIDENCE_PENDING`
- `PERSISTENCE_PENDING`
- `REQUIRES_HUMAN_REVIEW`
- `INCONCLUSIVE`
- `BLOCKED_RECOVERY_QUEUED`
- `COMPLETED`
- `SUPERSEDED`

Transições são validadas por uma função determinística. Não permitir saltos de `RECEIVED` para `COMPLETED`, nem `COMPLETED` sem CC, RO, retorno, revisão do horizonte e evidência verificada. Reabertura cria novo ciclo ligado por `supersedes_cycle_id`; nunca altera o evento histórico.

## 5. Modelo de domínio e contratos

O contrato JSON Schema complementar define o envelope mínimo do ciclo. Ele deliberadamente não inventa:
- nomes ou critérios das nove fases SDTAN;
- critérios dos três portões;
- definições das 14 dimensões;
- definições canônicas dos oito estados;
- formulações originais das regras ainda não recuperadas.

Campos não resolvidos devem ser nulos/ausentes com finding explícito e bloqueio de qualquer operação que dependa deles. Uma rota alternativa pode operar somente em escopo claramente delimitado, sem alegar recuperar a fonte ausente.

### 5.1 Identidades do registro

Cada ciclo contém:
- `cycle_id`, `target_id`, `horizon_id`, `schema_version`;
- `source_snapshot`: repositório, commit exato, caminho, hash, versão e timestamp;
- `consent`: sujeito/autoridade, escopo, finalidade, timestamp e revogabilidade;
- `epistemic_claims`: claim, modalidade, confiança calibrada quando justificável, limites e refs;
- `cc`: investigação, alternativas, lacunas, autoauditoria e evidências;
- `ro`: metabolismo, contradições, riscos, correção, prevenção e evidências;
- `reciprocal_return`: mudanças do CC após RO e reabertura do escopo;
- `horizon_delta`: o que permanece, muda, amplia e continua indeterminado;
- `temporal_review`: passado, presente e projeções futuras;
- `three_axes`: comprimento, altura/responsabilidade e profundidade;
- `findings`, `evidence_refs`, `event_refs`, `status`.

### 5.2 Estados epistêmicos

Separar pelo menos:
- `OBSERVED`: observação direta com contexto;
- `SOURCE_ATTESTED`: conteúdo atestado por fonte identificada;
- `TRADITIONAL_CLAIM`: claim atribuído a uma tradição/fonte específica;
- `INTERPRETATION`: interpretação;
- `INFERENCE`: inferência com premissas explícitas;
- `HYPOTHESIS`: hipótese testável ou investigável;
- `PROJECTION`: futuro/estimativa;
- `UNMEASURABLE`: não mensurável pelo método disponível;
- `UNKNOWN`: desconhecido;
- `BLOCKED`: bloqueado por dependência identificada.

`REAL`, `PROJETADO`, `HIPÓTESE` e `BLOQUEADO` permanecem rótulos operacionais do projeto, mas não devem ser confundidos com modalidade científica universal. O estado precisa ser contextualizado e vinculado à evidência.

## 6. Integração com os sete núcleos

A integração é transversal, sem transferir propriedade nativa de capacidades:

- **N01:** transporte Mesh, identidade, correlação, proveniência e persistência distribuída conforme seus contratos.
- **N02:** interpretação/modelos e composição de capacidades; toda saída preserva prompt/modelo/versão e modalidade epistêmica.
- **N03:** entrada e saída de áudio/fala; transcrição é fonte derivada, não substituto do áudio original quando este puder ser preservado legalmente.
- **N04:** interface para revisão humana, consentimento, findings, histórico e explicação de bloqueios.
- **N05:** recuperação de fontes, evidências e relações; resultados de retrieval não são automaticamente fatos.
- **N06:** cognição, análise, decomposição, comparação, planejamento e síntese, com contexto isolado por requisição.
- **N07:** orquestração do ciclo, policy gates, delegação, correlação, execução, auditoria, retomada e composição.
- **SARA:** adaptação regenerativa e validação sob contratos existentes, sem criar segundo RGO/ARA/ETR/ITR.

A topologia e a ordem de integração permanecem sujeitas ao contrato mestre e aos gates de commissioning existentes. Esta especificação não autoriza contornar a estabilização de N01–N06 nem antecipar commissioning N07.

## 7. Transporte das práticas de engenharia sênior

Aplicar ao próprio desenvolvimento do CC–EA–RO:

- Domain-Driven Design: linguagem ubíqua, bounded contexts, agregados e invariantes explícitos.
- Ports and Adapters: domínio independente de GitHub, SARA, Supabase, Mesh ou provedor de IA.
- Event Sourcing seletivo: trilha append-only para eventos críticos; snapshots derivados e reconstruíveis.
- CQRS quando leitura e escrita tiverem requisitos distintos; não introduzir complexidade sem necessidade.
- Workflow/Saga: ciclo retomável, compensações explícitas, deadlines, cancelamento e idempotência.
- Contract-first: JSON Schema/OpenAPI, versionamento semântico e compatibilidade testada.
- Secure by default: least privilege, consentimento, autorização separada de autenticação, proteção de dados, redaction e audit trail.
- Reliability: timeout, retry com backoff/jitter determinístico onde aplicável, circuit breaker, bulkhead, deduplicação e recuperação.
- Data integrity: canonicalização, hashes, checksums, schema validation, atomic writes e controle de concorrência.
- Quality engineering: unit, table-driven, property-based, fuzz, mutation, contract, integration, E2E real, regression, race, load e chaos tests.
- Observability: correlation/trace IDs, logs estruturados, métricas e spans; sem dados sensíveis em logs.
- Supply-chain: lockfiles determinísticos, SBOM quando aplicável, dependency review e verificação de artefatos.
- Release engineering: feature flags, canary, rollback/forward-fix e compatibilidade de migração.
- Documentation as code: ADRs, changelog, runbooks, threat model, matriz de cobertura e handoffs.
- Human factors: revisão humana para conflito de alto impacto, consentimento, ação irreversível ou ambiguidade material.

## 8. Invariantes de segurança e integridade

1. Nenhuma execução sem consentimento e escopo explícitos quando o objeto envolver dados pessoais, intervenção humana ou ação externa.
2. Nenhum claim sem modalidade epistêmica e proveniência.
3. Nenhum `COMPLETED` com finding crítico aberto, evidência inválida ou etapa obrigatória ausente.
4. Nenhuma promoção de hipótese, tradição ou interpretação para fato científico sem método e evidência próprios.
5. Nenhuma fusão de identidades ou tradições por analogia funcional.
6. Nenhum registro histórico é apagado para produzir consistência aparente.
7. Nenhum hash é aceito como prova de verdade; hash prova integridade do conteúdo referenciado, não sua veracidade.
8. Nenhum teste unitário ou mock é apresentado como E2E real.
9. Nenhuma contagem de fila é apresentada como contagem de execuções.
10. Nenhuma métrica ordinal é apresentada como medição física ou escala científica validada.
11. Falhas de infraestrutura são separadas de falhas de aplicação.
12. Ações irreversíveis exigem aprovação humana e plano de recuperação.

## 9. Estratégia de implementação incremental

### Fase 0 — Reconciliação de fontes (bloqueante)
- Capturar HEADs atuais de todos os repositórios e submódulos.
- Recuperar documentação integral e regras faltantes sem reconstrução por inferência.
- Reconciliar a fonte CC–RO, o engine Python e o pacote Go RGO.
- Produzir matriz claim → fonte → implementação → teste → runtime → persistência.

### Fase 1 — Contrato e modelo
- Validar JSON Schema com exemplos positivos e negativos.
- Definir compatibilidade de versão e migrações.
- Modelar ciclo e transições como pacote puro, sem side effects.
- Criar ADR de autoridade: fonte CC–RO, projeção SOUL, Envelope RGO e SARA.

### Fase 2 — Motor determinístico
- Implementar validador de ciclo, máquina de estados e gates.
- Criar persistência append-only e idempotência.
- Integrar Evidence Verifier e Horizon Manager.
- Proibir completion por mera presença na fila.

### Fase 3 — Integração Mesh/SARA
- Adaptar o contrato ao RGO existente sem duplicar autoridade.
- Integrar por capability registry e Mesh canonical.
- Testar correlação, timeout, cancelamento, retries e deduplicação.
- Preservar autonomia e ownership de N01–N06.

### Fase 4 — Validação e commissioning
- Testes de contrato, regressão, fuzz, race, integração e E2E real.
- Execução em ambiente controlado com evidência recuperável.
- Verificação de persistência, retomada, reabertura e auditoria.
- Aprovação humana dos gates e liberação gradual.

### Fase 5 — Evolução recursiva
- Cada finding gera candidato de prevenção e teste de regressão.
- Candidatos a RG passam por análise de cobertura, duplicidade, proveniência e aprovação.
- Reaplicar cada degrau ao horizonte inteiro, sem marcar alvos não executados.
- Medir reincidência e eficácia ao longo de ciclos sucessivos.

## 10. Matriz mínima de testes

| Caso | Entrada | Resultado obrigatório |
|---|---|---|
| T-001 | ciclo sem consentimento obrigatório | bloqueado; sem execução |
| T-002 | fonte sem hash/commit | bloqueado ou inconclusivo |
| T-003 | CC concluído, RO ausente | não concluído |
| T-004 | RO concluída, retorno ausente | não concluído |
| T-005 | horizonte sem delta nos quatro campos | bloqueado |
| T-006 | futuro sem rótulo PROJECTION | inválido |
| T-007 | evidência sem referência verificável | inválido |
| T-008 | alvo apenas enfileirado | cycle_executed=false |
| T-009 | regra histórica ausente | rota alternativa sem alegar recuperação |
| T-010 | duplicidade de target_id | rejeitar manifesto |
| T-011 | retry da mesma requisição | idempotência; sem evento duplicado |
| T-012 | timeout durante persistência | estado recuperável; nunca sucesso |
| T-013 | tradição/fonte divergentes | preservar ramos e conflito |
| T-014 | escala ordinal agregada em média | rejeitar resumo enganoso |
| T-015 | tentativa de apagar evento histórico | rejeitar |
| T-016 | reabertura de ciclo concluído | novo ciclo superseding; histórico preservado |
| T-017 | hash válido de conteúdo falso | integridade aceita; veracidade não inferida |
| T-018 | CI passa sem runtime E2E | CI_VALIDATED; ONLINE_VERIFIED não declarado |

## 11. Critérios de aceite

A arquitetura só poderá ser promovida de PROJETADO para IMPLEMENTED quando:
- o schema estiver validado em CI;
- a máquina de estados estiver implementada e coberta por testes;
- os gates impedirem conclusão prematura;
- a trilha de proveniência for persistida e verificável;
- a integração não duplicar autoridade RGO/SARA;
- o Horizon Manager preservar a revisão cumulativa;
- os testes negativos e de regressão forem aprovados;
- a documentação refletir o código real.

Só poderá ser promovida a INTEGRATED quando os contratos entre núcleos e SARA forem comprovados. Só poderá ser ONLINE_VERIFIED quando houver execução real E2E com peers, credenciais, logs e artefatos recuperáveis.

## 12. Decisões pendentes — não preencher por imaginação

- Expansão canônica de EA no nome CC–EA–RO.
- Definições originais SDTAN (9 fases).
- Critérios canônicos dos 3 portões.
- Definições e critérios das 14 dimensões.
- Definições canônicas dos 8 estados.
- Recuperação literal das RG-31/32, RG-99–102 e referências RG-135–138.
- Autoridade exata de persistência para cada classe de artefato.
- Versão e endpoint de integração do engine CC–RO atual.
- HEADs atuais e evidência de execução dos sete núcleos.

## 13. Estado desta entrega

- Auditoria documental inicial: REAL, escopo parcial e declarado.
- Arquitetura de integração: PROJETADO.
- JSON Schema: PROJETADO até validação automática.
- Código de runtime: NÃO ALTERADO.
- Main: NÃO ALTERADA.
- CI desta branch: ainda não executada.
- Integração Mesh/SARA: NÃO DEMONSTRADA.
- Execução semântica global: NÃO DECLARADA.
- Próxima ação: reconciliar HEADs atuais e aprovar os contratos faltantes antes de implementação de runtime.

**Princípio final:** o SOUL não deve apenas armazenar o CC–EA–RO como conhecimento. Deve materializar suas operações em mecanismos verificáveis, sem confundir representação com realidade, execução com intenção ou preservação com estagnação.


## 14. Auditoria forense cumulativa — atualização de 2026-12-27

A auditoria detalhada, com inventário de repositórios/HEADs, grafo de PRs, estados de CI, achados priorizados P0/P1/P2 e plano de execução de início, meio e fim está em:

- docs/CCRO_SOUL_FORENSIC_AUDIT_EXECUTION_PLAN_2026-12-27.md

Correções importantes desta reauditoria:
- A PR #15 possui validador relacional e preflight em horizon.py. A integração ao engine_v2.cycle foi implementada na PR #19, Draft/open e aguardando CI; até a aprovação dessa branch, não promover a integração ao motor principal/CLI.
- As PRs #16/#17 contêm os mesmos blobs de manifestação e ambas divergem da HEAD atual da #15; #18 está empilhada sobre #17. Não fazer merge direto.
- manifestation.py ainda não vincula evidência ao artifact_id, ao teste e ao runtime observado. Hash válido não prova pertinência semântica.
- data/manifestations.v6.json, fonte declarada dos 19 órgãos da proposta #18, não foi encontrada nas referências consultadas; seu SHA não foi verificado.
- O schema v0.1 desta PR é preservado. O contrato aditivo contracts/ccro-cycle.schema.v0.2.json acrescenta autoauditoria obrigatória, consentimento e autorização condicionais, evidências tipadas, múltiplas fontes, quatro modos recursivos, fé como relação própria, frutos separados de regras e três eixos como comprimento/altura-responsabilidade/profundidade. O schema foi parseado como JSON e passou 10 assertions estruturais; ainda não foi validado por um validator JSON Schema draft 2020-12 nem implementado em runtime.
- O schema v0.1 permitia ciclo COMPLETED sem self_audit obrigatório, sem concessão de consentimento quando exigido e com findings CRITICAL/OPEN. A v0.2 fecha esses casos na estrutura; validação de referências, transições e hash chain ainda exige código.
- SARA #48 falhou com 191 testes aprovados e 3 falhos. A #50 passou em workflow específico, mas é branch irmã e não está incorporada à #48.
- N07 #178 corrige escopo e bypass forjável por metadata, mas o preflight ainda não exige estado DURABLE_VERIFIED; FILE_BACKED_NOT_RESTART_VERIFIED não comprova restart recovery. A metadata continuity_record_require_durable também precisa deixar de ser controlada pelo chamador.

## 15. Estado atual da entrega documental

- PR #181 continua Draft/open, sem merge.
- HEAD atual desta branch: d00a9ed76cdf088b85098af67126abd7cf1977f0.
- Arquivos nesta PR: documento de arquitetura, schema v0.1, schema v0.2 e auditoria/plano mestre.
- Nenhum runtime N07 foi alterado por esta PR.
- O schema v0.2 é PROJETADO / NÃO VALIDADO POR RUNTIME.
- A auditoria é um baseline forense atualizado; fases 1–8 do plano permanecem em execução ou bloqueadas conforme a tabela do relatório.

A sigla EA permanece sem expansão canônica recuperada. Ela é preservada no histórico do documento, mas não é introduzida como novo conceito do CC–RO sem definição e fonte.
