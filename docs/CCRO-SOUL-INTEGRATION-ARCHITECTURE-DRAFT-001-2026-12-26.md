# Arquitetura de integração do Campo da Compreensão–Regra de Ouro no SOUL

**ID:** CCRO-SOUL-ARCH-001  
**Versão:** 0.1.0-draft  
**Data:** 2026-12-26  
**Estado:** PROPOSTA ARQUITETURAL DOCUMENTAL; NÃO CANONIZADA; NÃO IMPLEMENTADA; NÃO TESTADA EM RUNTIME.  
**Escopo:** integração transversal CC–RO na arquitetura federada SOUL, sem criar núcleo adicional e sem substituir autoridades existentes.  
**Base de evidência:** documentação, código e contratos auditados nos repositórios N01–N07, SARA e CC–RO; snapshot federado atualizado em 2026-12-27.  
**Regra de preservação:** aditivo, não destrutivo, sem renumeração de RG, sem alteração de contratos Mesh existentes, sem mudança de runtime, sem alteração de main.

---

## 0. Resumo executivo

Este documento especifica como os fundamentos já desenvolvidos no Campo da Compreensão (CC) e na Regra de Ouro (RO) podem orientar, governar e retroalimentar o SOUL como um sistema federado de núcleos especializados.

A integração não transforma CC–RO em um novo núcleo, serviço concorrente, banco de memória paralelo ou motor universal que substitua componentes existentes. CC–RO é tratado como **modelo transversal de compreensão, governança, metabolismo de aprendizagem, proveniência e avaliação de frutos**. Suas responsabilidades são distribuídas por contratos e pontos de integração, enquanto cada runtime conserva sua autoridade funcional.

A arquitetura distingue três planos:

1. **Plano de execução:** N01–N07 e SARA continuam executando suas capacidades próprias.
2. **Plano de governança e metabolismo:** CC–RO orienta ingestão, distinção, relação, avaliação, correção, reinvestimento e autoauditoria por meio de SARA e de contratos transversais.
3. **Plano de continuidade:** SARA é o proprietário arquitetural designado para memória/continuidade; a autoridade operacional de persistência durável ainda depende de ledger, read-back e recuperação demonstrados no head integrado. O código atual de SARA oferece persistência configurável, não prova por si só um ledger durável sempre ativo. N07 coordena, mas não se torna autoridade concorrente.

A integração deve ser incremental, compatível e verificável. Uma formulação conceitual não é implementação; um contrato documentado não é execução; um teste local não é integração distribuída; CI verde não é prova de operação online.

## 1. Objetivos e não objetivos

### 1.1 Objetivos

- Preservar identidade, diferença, contexto, proveniência e histórico de cada participante, fonte, capacidade, evento e fruto.
- Tornar a relação uma entidade de primeira classe no modelo de compreensão, sem reduzi-la a uma seta ou a uma soma de participantes.
- Distinguir participantes, relação, fruto emergente, efeitos e reinvestimento.
- Aplicar CC–RO ao próprio CC–RO, ao SOUL, aos núcleos, aos contratos, aos agentes, aos avaliadores e aos critérios de validação.
- Permitir ciclos simultâneos e recursivos sem impor uma máquina de estados metafísica rígida ao runtime.
- Fazer o aprendizado útil retornar aos componentes responsáveis, preservando escopo, autoridade e proveniência.
- Garantir que acolhimento universal não signifique aceitação automática, execução irrestrita, retenção indiscriminada ou confiança em conteúdo não verificado.
- Fornecer critérios de aceitação, falha, contenção, reparo, rollback e recuperação.

### 1.2 Não objetivos

- Criar N08, outro serviço de memória ou uma segunda autoridade de continuidade.
- Substituir ARA, ETR, ITR, RegenerativeLoop, DecisionTrace, RegenerativeMemory, ERU, N01 ou N07.
- Alterar ou versionar o envelope Mesh atual apenas para acomodar semântica CC–RO.
- Transformar premissas espirituais/metafísicas em fatos científicos ou em comportamento de runtime sem contrato técnico.
- Exigir que todos os núcleos executem todas as capacidades em cada interação.
- Prometer consciência subjetiva, autoevolução ilimitada, ausência de falhas ou causalidade retroativa física.
- Reabrir indefinidamente o escopo de release v1 do SOUL.

## 2. Fundamentos CC–RO traduzidos em invariantes de engenharia

Os fundamentos abaixo são tratados como requisitos de projeto e governança. Onde ainda não há contrato ou teste, o estado permanece PROPOSTO.

| Fundamento CC–RO | Tradução arquitetural | Invariante verificável |
|---|---|---|
| Acolher tudo como objeto de investigação | Entrada não é descartada silenciosamente por novidade, conflito ou desconhecimento | Toda entrada rejeitada, bloqueada ou ignorada tem motivo, escopo e proveniência |
| Preservar identidade e diferença | Identidades e tipos dos participantes não são fundidos | IDs, origem, versão e papel permanecem recuperáveis |
| Relação é constitutiva | A interação tem contexto, participantes, condições e efeitos próprios | Relações são rastreáveis por correlation/trace e metadados de domínio |
| 3×1 | Participantes, relação e fruto são dimensões distintas e conectadas | O resultado não é confundido com o participante nem com a relação |
| Escada cumulativa | Mudanças acrescentam camadas e preservam genealogia | Nenhuma evolução destrutiva sem migração aprovada e evidência |
| Vacina recursiva | Falhas geram detecção, contenção, correção e regressão | Findings aceitos produzem ação rastreável ou justificativa de não ação |
| Autoaplicação | O avaliador, o teste e o critério também são auditáveis | Evidência de validação identifica versão do alvo, instrumento e critério |
| Simultaneidade | Vários modos podem participar de uma passagem | O ciclo não presume exclusividade entre criar, sustentar e transformar |
| Fé diante do desconhecido | Incerteza pode orientar investigação prudente | Hipóteses e compromissos são rotulados; não viram fatos por confiança |
| Manifestação e fruto | Intenção, execução e efeito são estados distintos | Só há fruto executado quando há evidência do efeito no domínio apropriado |

**Regra de segurança:** “acolher” significa receber para avaliação e preservar o registro necessário; não significa confiar, obedecer, executar, fundir, publicar ou persistir indefinidamente. Decisões de execução continuam sujeitas a autorização, segurança, ética, privacidade e políticas do domínio.

## 3. Modelo de domínio relacional

### 3.1 Entidades conceituais

- **Participant:** núcleo, serviço, agente, pessoa, ferramenta, fonte ou processo que participa de uma interação.
- **Relation:** interação contextualizada entre um ou mais participantes, com tipo, condições, escopo, direção, tempo e evidência.
- **Fruit:** resultado ou efeito emergente da relação. Pode ser artefato, decisão, descoberta, capacidade, falha, risco, reparo, ausência justificada de ação ou resultado indeterminado.
- **Effect:** consequência atribuível com grau de confiança explícito a participante, relação, ambiente ou ciclo posterior.
- **Evidence:** observação, teste, log, resposta, artefato ou fonte que sustenta uma afirmação.
- **Decision:** decisão de reutilizar, melhorar, fundir, criar, conter, rejeitar ou não agir, com justificativa.
- **Cycle:** unidade rastreável de trabalho que conecta entrada, auditoria, estratégia, execução, validação, persistência e feedback.
- **Provenance:** cadeia de origem, transformação, versão, autoridade e vínculos do objeto.

### 3.2 Fruto não é sinônimo de sucesso

O fruto pode ser POSITIVE, NEGATIVE, MIXED, NEUTRAL ou UNKNOWN. Um resultado negativo ou misto continua sendo um fruto observável da relação, mas não é promovido como capacidade. A RO deve acolhê-lo, conter dano, preservar evidência, corrigir causas demonstráveis e reinvestir o aprendizado de modo proporcional.

### 3.3 Registro canônico candidato

O esquema abaixo é um contrato lógico proposto, não um schema remoto nem uma implementação já existente:

- `fruit_id`: identificador estável e não reutilizável.
- `schema_version`: versão explícita do contrato.
- `cycle_id` e `correlation_id`: vínculo com ciclo e transação distribuída.
- `participants[]`: identidade, tipo, papel, versão e autoridade de cada participante.
- `relation`: tipo, direção, contexto, condições, escopo e janela temporal.
- `inputs[]`: referências a entradas com proveniência, não cópias desnecessárias de conteúdo sensível.
- `outcome`: descrição estruturada e estado do resultado.
- `effects[]`: alvo, efeito, latência, confiança e evidência.
- `evidence_refs[]`: referências imutáveis a logs, testes, traces e artefatos.
- `uncertainty[]`: desconhecidos, alternativas e limites de inferência.
- `risk`: classificação, severidade, reversibilidade e contenção.
- `decision`: REUSE, IMPROVE, FUSE, CREATE, CONTAIN, REJECT ou JUSTIFIED_NONE.
- `maturity`: PROPOSED, STRUCTURAL, TESTED, INTEGRATED ou OPERATIONAL.
- `reinvestment`: destino autorizado, responsável, pré-condições e gatilho.
- `created_at`, `updated_at`, `actor`, `provenance_chain`.

Conteúdo integral, dados pessoais, segredos e payloads sensíveis não devem ser copiados para o ledger por conveniência. Usar referências, minimização, controle de acesso, retenção e exclusão conforme a política aplicável.

## 4. Topologia e autoridade: quem faz o quê

A topologia existente permanece soberana. O CC–RO atravessa os limites por interfaces, sem assumir o lugar dos núcleos.

| Componente | Autoridade preservada | Aplicação CC–RO proposta |
|---|---|---|
| N01 | Coordenação/registry, descoberta, validação de envelope e delegação | Propagar identidade, origem/destino, correlation e metadados de auditoria; não julgar semanticamente capacidades alheias |
| N02 | Runtime especializado Gemini/conversa, conforme contrato do núcleo | Preservar contexto, fontes, hipóteses e distinção entre geração e evidência |
| N03 | Percepção auditiva e fala | Proveniência de mídia, condições de processamento, confiança e vínculo entre áudio, transcrição e interpretação |
| N04 | UI, documentos, ferramentas e artefatos | Exibir estados reais, proveniência, decisões e frutos sem transformar propostas em resultados |
| N05 | Retrieval e recuperação de informação | Preservar fonte, trecho, data, escopo, ranking e incerteza; não converter recuperação em validação automática |
| N06 | Cognição e processamento especializado | Explicitar transformação, versão do modelo, entradas relevantes, limites e resultado |
| N07 | Control plane, orquestração, roteamento, federação e SuperGPU | Coordenar ciclos distribuídos, timeout, cancelamento, correlação, autorização e agregação; não duplicar memória regenerativa |
| SARA | ARA/ETR/ITR, auditoria, ética, estratégia, regeneração, memória, proveniência, rollback e governança interna | Autoridade primária para metabolismo regenerativo, autoauditoria, decisão de reinvestimento e continuidade persistente |

**Importante:** os papéis N02, N04, N05 e N06 precisam ser reconciliados com seus contratos e heads atuais antes de qualquer alteração de código. Esta tabela registra a topologia declarada no projeto e no contexto de arquitetura; não prova estado operacional de todos os peers.

### 4.1 Separação de autoridades

- N01 coordena o Mesh; não substitui a inteligência especializada.
- N07 orquestra execução federada; não se torna dono de toda a semântica nem da memória persistente.
- SARA regenera, audita e mantém a continuidade sob suas próprias interfaces; não se torna N08.
- Cada núcleo é autoridade sobre suas capacidades nativas e seus dados de domínio.
- O CC–RO é governança transversal e contrato semântico; não é um runtime paralelo nem um novo banco.

Conflitos de autoridade devem ser resolvidos por contrato explícito, não por “última escrita vence”.

## 5. Modelo de ciclo: compatível com o fluxo SARA e sem FSM rígida

O fluxo documentado de SARA permanece a espinha dorsal de execução:

INGESTION → AUDIT → REGENERATION → IDENTITY → ETHICS → STRATEGY → EXECUTION → VALIDATION → PERSISTENCE → SNAPSHOT → MONITORING → GOVERNANCE.

CC–RO deve ser aplicado transversalmente a cada fase, e não acrescentado como uma décima terceira fase paralela.

| Fase SARA | Lente CC–RO | Saída/controle esperado |
|---|---|---|
| INGESTION | Acolher sem aceitar automaticamente | Entrada identificada, classificada e vinculada à origem |
| AUDIT | Distinguir, relacionar e investigar | Findings, alternativas, lacunas e evidências |
| REGENERATION | Metabolizar sem apagar | Plano de mudança aditivo, diff e preservação |
| IDENTITY | Preservar singularidade e limites | Identidade, escopo e autoridade validados |
| ETHICS | RO sob limites de segurança | Permissão, bloqueio, contenção ou revisão |
| STRATEGY | Brahmā/Viṣṇu/Śiva como lentes simultâneas | Criar, sustentar e transformar avaliados em conjunto |
| EXECUTION | Manifestar somente ação autorizada | Resultado real, erro real ou NOT_RUN |
| VALIDATION | Fruto + evidência + autoauditoria | PASS/FAIL/INDETERMINATE e justificativa |
| PERSISTENCE | Escada cumulativa e proveniência | Registro durável, escopado e recuperável |
| SNAPSHOT | Reversibilidade e vacina recursiva | Checkpoint/rollback com integridade |
| MONITORING | Efeitos imediatos e diferidos | Métricas, trace, drift e regressões |
| GOVERNANCE | Reinvestimento e responsabilidade | Decisão, destino, prazo e autoridade |

Os três modos Brahmā (início/criação), Viṣṇu (continuidade/sustentação) e Śiva (transformação/renovação) são **lentes simultâneas**. Um pode estar em primeiro plano, mas os outros não desaparecem. Não se codifica uma sequência metafísica rígida nem se presume que cada requisição execute todos os modos como etapas técnicas.

O ciclo é uma unidade de trabalho operacional; o ciclo metafórico/filosófico de manifestação é uma lente de interpretação. Os dois podem relacionar-se, mas não devem ser confundidos.

## 6. Relação com a Escada de Jacó e matriz 27

A Escada de Jacó permanece cumulativa, com o primeiro degrau simbólico já definido no corpus CC–RO: óvulo fecundado/zigoto. A escada não é substituída por uma topologia Mesh nem por uma sequência de releases.

A matriz 27 (3 tempos × 3 dimensões × 3 aspectos) é uma grade de investigação, não 27 serviços, tabelas ou tarefas obrigatórias. Sua eventual representação digital deve preservar a distinção entre:
- tempo: passado, presente e futuro;
- dimensão: altura, comprimento e profundidade;
- aspecto: unidade, diferenciação e relação.

Uma revisão atual pode reinterpretar decisões passadas e corrigir dependências ainda modificáveis. Não altera causalmente o passado físico nem reescreve logs imutáveis.

## 7. Contratos de integração sem quebrar o Mesh

### 7.1 Compatibilidade

O envelope canônico atual `soul-mesh/1` / `1.1.0`, correlation ID, nonce, timestamp, autenticação HMAC e proteção anti-replay permanecem inalterados nesta proposta.

A primeira integração deve usar metadados opcionais e compatíveis, ou um objeto de domínio transportado dentro do payload já aceito. Nenhum campo novo deve ser tornado obrigatório para peers antigos sem uma versão de contrato aprovada, adaptadores e testes de compatibilidade.

### 7.2 Contexto mínimo de auditoria

Campos opcionais candidatos, sempre com namespace e versão próprios:

- `ccro.schema_version`
- `ccro.cycle_id`
- `ccro.relation_id`
- `ccro.fruit_ref`
- `ccro.provenance_ref`
- `ccro.evidence_state`
- `ccro.decision_ref`

O Mesh continua responsável por transporte e correlação; CC–RO não deve redefinir `messageId`, `correlationId`, `source`, `target`, autenticação ou semântica de retry.

### 7.3 Regras de transporte

- Preservar correlation ID de ponta a ponta; cada hop pode ter message ID próprio conforme contrato Mesh.
- Validar origem, destino, assinatura, timestamp, nonce, tamanho e autorização antes de consumir conteúdo.
- Não colocar tokens, chaves ou credenciais em metadados CC–RO.
- Não tratar um resultado de transporte como fruto semântico validado.
- Timeout, retry e circuit breaker não podem duplicar execução não idempotente; exigir idempotency key ou política explícita.
- Cancelamento e deadline precisam propagar-se aos peers e ser registrados.
- Respostas parciais devem indicar completude, origem e falhas por peer.

## 8. Estados epistemológicos e estados de engenharia

Esses eixos são independentes. Uma proposta pode estar epistemicamente bem sustentada e ainda não implementada; código pode existir sem que sua hipótese de domínio esteja validada.

### 8.1 Estado epistemológico

- SOURCE_RECEIVED
- DERIVED_INTERPRETATION
- PROJECT_PREMISE
- TRADITIONAL_SOURCE
- ANALOGY
- HYPOTHESIS
- EMPIRICAL_EVIDENCE
- UNKNOWN / NOT_MEASURABLE

### 8.2 Estado de engenharia

- PROPOSED — desenhado, sem código.
- STRUCTURAL — código/contrato presente; não prova teste.
- TESTED — teste identificável passou em versão exata.
- INTEGRATED — interação real entre componentes comprovada.
- OPERATIONAL — ambiente implantado e saudável com evidência observável.
- BLOCKED — dependência ou condição impede avanço.
- NOT_RUN — não executado.
- FAILED — execução ocorreu e falhou.
- INDETERMINATE — evidência insuficiente ou contraditória.

Não colapsar esses estados num único selo “concluído”. “PASS” exige alvo, commit, comando/teste, resultado e evidência recuperável.

## 9. Continuidade, proveniência e autoridade de memória

A responsabilidade arquitetural pela continuidade é atribuída a SARA, mas a implementação durável ainda não está comprovada. No head atual, RegenerativeMemory pode persistir quando SARA_MEMORY_PATH está configurado; o ciclo chama persist_if_configured. DecisionTrace mantém uma cadeia local em memória e a integração IPFS permanece pendente. As PRs SARA #47–#50 continuam abertas. Até existir confirmação de escrita, read-back, restart recovery e teste de restauração no head integrado, não declarar SARA como ledger durável operacional. N07 mantém correlação e coordenação distribuída, sem cópia concorrente do ledger.

### 9.1 Registro de aprendizagem

Uma aprendizagem só pode ser considerada persistida quando houver:
1. referência estável;
2. escopo/tenant/owner definidos;
3. origem e cadeia de transformação;
4. integridade verificável;
5. confirmação de escrita do backend autoritativo;
6. read-back do conteúdo ou hash esperado;
7. política de retenção e acesso;
8. estratégia de backup/restore e teste de recuperação.

Uma resposta HTTP 200 sem read-back não prova persistência. Memória process-local não prova recuperação após restart. Vetor indexado não substitui registro de proveniência.

### 9.2 Evitar memórias concorrentes

- SARA é o proprietário designado da continuidade regenerativa; a autoridade durável permanece PENDENTE até prova de persistência, read-back, restart recovery, integridade e restore.
- N07 mantém estado operacional de execução e referências/correlation, não cópia autoritativa de memória semântica.
- Núcleos podem manter cache local com TTL e origem explícita; cache nunca prevalece sobre a fonte autoritativa.
- CC–RO define critérios de significado, proveniência e reinvestimento, mas não cria um novo ledger.
- Conflitos são preservados como versões/forks com origem; não são silenciosamente sobrescritos.

### 9.3 Privacidade e minimização

Acolhimento universal não exige armazenar tudo. Persistir somente o necessário, com base legal/consentimento quando aplicável, controle de acesso, segregação de segredos, retenção, eliminação e trilha de auditoria. Conteúdo sensível pode ser substituído por referência, hash ou resumo minimizado quando isso preservar a finalidade.

## 10. Segurança, ética e falhas

A RO não é um bypass de segurança. Toda execução continua submetida a autenticação, autorização, validação de entrada, limites de recurso, sandbox, políticas de domínio e revisão humana quando necessária.

### 10.1 Princípios fail-closed

- Credencial ausente ou inválida: bloquear operação protegida.
- Peer indisponível: retornar falha real, sem simular sucesso.
- Capacidade apenas declarada: não tratar como executável sem handler e prova.
- Proveniência ausente: reduzir confiança e bloquear usos que exijam origem verificável.
- Evidência conflitante: marcar INDETERMINATE e preservar alternativas.
- Risco elevado ou efeito irreversível: exigir aprovação/autorização explícita conforme política.
- Persistência não confirmada: não declarar ciclo durável nem convergência final.

### 10.2 Autoimunidade sem fechamento dogmático

A autoimunização deve detectar abuso, corrupção, replay, regressão, violação e inconsistência; não pode classificar crítica ou dissenso como ataque por padrão. O sistema precisa registrar falsos positivos, permitir revisão e manter critérios falsificáveis no domínio empírico.

### 10.3 Falhas e frutos negativos

Uma falha deve gerar finding com:
- componente e versão afetados;
- entrada/correlation;
- comportamento observado e esperado;
- evidência e reprodução;
- impacto, severidade e escopo;
- contenção imediata;
- causa confirmada ou hipótese;
- correção proposta;
- teste de regressão;
- decisão e responsável;
- condição de recuperação/fechamento.

## 11. Observabilidade e rastreabilidade

Toda operação federada que participe de um ciclo CC–RO deve permitir correlacionar:
- cycle_id;
- correlation_id;
- message_id por hop;
- participant/nucleus;
- capability e versão;
- provenance_ref;
- evidence_ref;
- fruit_ref, quando houver;
- decisão e estado;
- timestamps, duração, retry, timeout e cancelamento;
- trace de SARA e estado de persistência.

Logs não devem registrar segredos ou payloads sensíveis sem necessidade. Métricas agregadas devem ser separadas de conteúdo pessoal.

Indicadores técnicos candidatos:
- cobertura de proveniência por operação;
- proporção de resultados com evidência verificável;
- taxa de falhas de persistência/read-back;
- recuperação após restart;
- perda/duplicação de correlation;
- retries e efeitos colaterais duplicados;
- findings reincidentes;
- tempo de contenção e recuperação;
- divergência entre capacidade declarada e handler executável.

Nenhum indicador deve ser tratado como prova de compreensão subjetiva ou consciência.

## 12. Estratégia de validação

A validação deve ocorrer em camadas e sobre commits exatos.

### 12.1 Testes de contrato

- Schema válido/inválido e versionamento.
- Compatibilidade com peers que não enviam metadados CC–RO.
- Preservação de correlation e provenance refs por múltiplos hops.
- Rejeição de origem/destino, assinatura, nonce ou timestamp inválidos.
- Payload acima do limite.
- Campo desconhecido preservado ou rejeitado conforme política versionada.

### 12.2 Testes de domínio CC–RO

- Entrada conflitante é preservada e não aceita automaticamente.
- Identidades de participantes não se fundem.
- Relação é registrada separadamente dos participantes.
- Fruto negativo não é classificado como sucesso.
- Hipótese, analogia e evidência empírica não são confundidas.
- Decisão JUSTIFIED_NONE/REJECT é rastreável.
- Autoauditoria examina avaliador, instrumento e critério.
- Reinvestimento respeita autoridade e escopo.

### 12.3 Testes de continuidade

- Persistir, encerrar processo, reiniciar e recuperar.
- Verificar hash/integridade e proveniência após read-back.
- Testar isolamento de escopo e autorização.
- Testar backup e restore.
- Reproduzir conflito de versões sem perda silenciosa.
- Testar indisponibilidade do backend e comportamento fail-closed.

### 12.4 Testes distribuídos

- Um ciclo nativo não-ping atravessa N07 → peer → N07 com correlation preservada.
- Timeout, retry, cancelamento e peer parcial.
- Idempotência e deduplicação de efeitos.
- SARA indisponível/não configurado sem fallback falso.
- Fruto/resultado referenciado no trace de SARA e nos hops N07.
- E2E em ambiente com os peers realmente disponíveis.

CI verde em um repositório não prova integração entre serviços implantados. Somente E2E real, com identidade, correlation, resultado nativo e evidência read-back, comprova integração.

## 13. Plano incremental de adoção

A adoção é deliberadamente aditiva e condicionada a evidência.

### Fase 0 — Reconciliação documental (AGORA)

- Reconciliar a genealogia das PRs #11, #13 e #14 do repositório CC–RO.
- Confirmar o estado atual dos contratos e heads N01–N07 e SARA.
- Reconciliar os inventários de RG, órgãos e formulações sem converter contagens semânticas em regras canônicas.
- Mapear conceitos existentes para componentes e contratos existentes.
- Identificar lacunas e conflitos; não alterar runtime.

**Saída:** crosswalk aprovado, lacunas explícitas e plano de mudanças mínimas.

### Fase 1 — Contrato lógico e adaptadores

- Revisar e versionar o modelo de relação/fruto/proveniência.
- Escolher o ponto de extensão compatível com o envelope atual.
- Criar adaptadores sem mudar comportamento padrão de peers legados.
- Definir autorização, idempotência, escopo e limites.

**Gate:** contrato validado, testes de compatibilidade e aprovação do proprietário do runtime.

### Fase 2 — SARA como metabolismo/continuidade

- Integrar os registros ao fluxo existente de SARA.
- Confirmar autoridade real do ledger e checkpoint automático.
- Demonstrar persistência, read-back, restart recovery, integridade e escopo.
- Manter N07 como orquestrador e correlation plane.

**Gate:** testes de recuperação e prova de ausência de ledger concorrente.

### Fase 3 — Federação N07 e núcleos

- Propagar referências CC–RO como metadados opcionais.
- Preservar correlation, segurança, ownership e cancelamento.
- Habilitar primeiro um fluxo nativo ponta a ponta, depois expandir.
- Não ligar todos os peers simultaneamente sem evidência por peer.

**Gate:** E2E nativo com fonte, destino, capability, versão, correlation e resultado verificados.

### Fase 4 — Interface, observabilidade e governança

- N04 apresenta estados epistemológicos e de engenharia separados.
- N05 recupera proveniência e evidência com escopo.
- N06/N02 fornecem resultados com limites e versões.
- SARA produz findings, decisões, snapshots e reinvestimento.
- N07 expõe estado federado e falhas reais.

**Gate:** auditoria de ponta a ponta e recuperação demonstradas.

### Fase 5 — Operação e evolução controlada

- Monitorar frutos e efeitos diferidos.
- Revisar findings recorrentes e falsos positivos.
- Fazer mudanças por PRs pequenas, aditivas e rastreáveis.
- Encerrar escopo v1 conforme gates existentes; evoluções posteriores recebem versão e justificativa próprias.

## 14. Critérios de aceitação globais

A integração só pode ser declarada **INTEGRATED** quando todos os itens aplicáveis abaixo tiverem evidência em commit/ambiente identificável:

1. CC–RO não cria novo núcleo nem autoridade concorrente.
2. Ownership de capacidades permanece nos núcleos especializados.
3. Relação, participante, fruto, efeito e evidência são distinguíveis.
4. Proveniência e correlation sobrevivem aos hops distribuídos.
5. SARA mantém continuidade persistente com read-back e recuperação.
6. N07 coordena sem duplicar o ledger.
7. Execução não autorizada, credencial ausente e capacidade não implementada falham de forma explícita.
8. Hipótese, premissa, analogia e evidência permanecem rotuladas.
9. Testes de contrato, segurança, regressão, recuperação e E2E passam no head exato.
10. Logs, traces, decisões e artefatos permitem auditoria sem exposição indevida de dados.

Estados de conclusão:
- DOCUMENTED: especificação revisada.
- STRUCTURAL: código e testes locais presentes.
- TESTED: testes do head exato aprovados.
- INTEGRATED: interação real entre componentes comprovada.
- OPERATIONAL: implantação online com health/ready, persistência e E2E.
  
Nenhuma etapa herda automaticamente o estado da anterior.

## 15. Riscos arquiteturais e mitigação

| Risco | Consequência | Mitigação |
|---|---|---|
| CC–RO virar um módulo monolítico | Acoplamento e duplicação de autoridade | Governança transversal, bounded contexts e adaptadores |
| N07 virar memória global | Conflito com SARA e estado divergente | N07 mantém execução/correlation; SARA mantém continuidade |
| Cada núcleo criar seu próprio fruit ledger | Fragmentação e divergência | Contrato lógico comum e autoridade de persistência única |
| Adicionar metadados obrigatórios ao Mesh | Quebra de compatibilidade | Campos opcionais, versionamento e testes de contrato |
| “Acolher tudo” virar execução irrestrita | Risco de segurança e abuso | Separar ingestão, confiança, autorização e execução |
| “Autoimunidade” bloquear crítica | Dogmatismo e perda de correção | Revisão, falsos positivos e critérios verificáveis |
| Contagens conceituais virarem IDs canônicos | Colisão e dívida de migração | Preservar genealogia; canonização somente após reconciliação |
| Confundir CI com operação | Declaração falsa de integração | Gates estruturais, E2E e operação independentes |
| Telemetria armazenar dados demais | Exposição de privacidade | Minimização, referências, escopo e retenção |
| FSM de ciclo metafórico controlar runtime | Rigidez e falsa semântica | Lentes simultâneas, ciclo técnico separado de metáfora |

## 16. Decisões em aberto que bloqueiam implementação

1. Qual é o contrato canônico de fruto já existente na PR #11 e como ele se relaciona com o estado atual de `fusion` e `horizon_update`?
2. Quais partes da PR #13 e #14 já estão reconciliadas ou duplicadas no branch principal do CC–RO?
3. Qual implementação de SARA é a autoridade efetivamente integrada para continuidade, e quais commits/PRs a contêm?
4. O checkpoint automático ocorre para toda descoberta relevante ou depende de campo opcional do chamador?
5. Quais são os contratos e heads atuais de N02, N04, N05 e N06, e quais repositórios são suas fontes canônicas?
6. Quais campos do envelope Mesh podem carregar referências sem mudança de versão e quais limites de payload se aplicam?
7. Qual backend de persistência está ativo, com schema/migrations, read-back e restore demonstrados?
8. Como reconciliar os registros RG, as famílias conceituais, os órgãos e as cinco camadas sem renumerar nem apagar genealogia?

Enquanto essas decisões estiverem abertas, a arquitetura pode orientar a reconciliação, mas não autoriza implementação presumida.

## 17. Proveniência desta proposta e evidência atual

Esta proposta deriva, sem substituir, dos seguintes artefatos consultados:

- Repositório CC–RO, PR #11: auditoria fundacional, CTC, matriz 27, Escada de Jacó, fruto relacional e autoaplicação.
- Repositório CC–RO, PR #13: inventário/crosswalk de famílias e persistência (estado relatado/documental a reconciliar).
- Repositório CC–RO, PR #14: centro CC–RO, relações deva–devī, simultaneidade dos ciclos, fé, manifestação e fruto.
- N01 `MESH_STATUS.md` e PR #111: coordenação/registry, HortaCore e limite atual de persistência process-local.
- N02 PR #65: proposta de adaptador RGO; ainda aberta.
- N03 PR #23 e documentação de áudio/fala: fronteira RGO e especialização auditiva; ainda sem integração federada concluída.
- N04 PR #53: proposta de proveniência de execução e artefatos; ainda aberta.
- N05 PR #55: proposta de RGO Finding/retrieval; ainda aberta.
- N06 PR #49: gate de capacidade externa ainda não ativada; ainda aberto.
- N07 `docs/SARA_INTEGRATION.md`, `RELEASE_GATES_V1.md`, `SOUL_EXECUTION_QUEUE.md`, `soul-nuclei.json` e workflows: autoridade de coordenação, gates, manifesto e estado de CI.
- SARA `docs/SARA_FEDERATION_BLUEPRINT.md` e código de RegenerativeMemory/DecisionTrace: arquitetura de continuidade e limites atuais de persistência.
- CC–RO PR #15: validador relacional e preflight em branch Draft; horizon.py não é importada nem chamada por engine_v2.py, portanto o preflight ainda não está integrado à CLI principal nem ao SOUL.

### Estado da evidência desta edição

- **REAL:** os documentos e os arquivos de código citados foram recuperados dos repositórios indicados.
- **REAL:** o branch desta proposta foi criado a partir de `main` no repositório N07.
- **REAL:** os sourceRefs externos de N01–N06 e SARA no manifesto/crosswalk estão defasados em relação aos HEADs atuais; a verificação de sourceRefs do N07 é manual, não automática.
- **REAL:** o head atual de SARA tem persistência configurável em RegenerativeMemory; não foi demonstrado que o ledger durável está sempre ativo ou recuperável.
- **PROPOSTO:** este modelo de integração transversal, contratos lógicos, fases e critérios de aceitação.
- **NÃO IMPLEMENTADO NO SOUL:** nenhum runtime, schema, endpoint ou envelope distribuído foi alterado por esta proposta; o PR #15 do repositório CC–RO permanece Draft e separado.
- **NÃO TESTADO NESTA PROPOSTA:** nenhum teste de software ou E2E foi executado por este PR documental.
- **NÃO DEMONSTRADO:** integração online do CC–RO com todos os núcleos.
- **BLOQUEADO PARA IMPLEMENTAÇÃO DISTRIBUÍDA:** refresh do manifesto, reconciliação de continuidade e decisões abertas na seção 16.

## 18. Regra de mudança

Qualquer implementação futura deve:
1. reler o head atual do repositório e dos peers afetados;
2. identificar contrato e autoridade existentes;
3. propor o menor diff aditivo;
4. preservar código, branches, PRs, commits, testes e proveniência;
5. adicionar testes de compatibilidade e regressão;
6. executar no head exato;
7. fazer read-back dos artefatos persistidos;
8. registrar evidência e limites;
9. não fazer merge ou deploy sem autorização e gates explícitos.

**Conclusão:** CC–RO passa a ter nesta proposta um lugar arquitetural transversal no SOUL: não como mais um núcleo, mas como a gramática de compreensão, relação, evidência, fruto, aprendizagem e governança que atravessa os núcleos sem apagar suas identidades nem suas autoridades. A manifestação técnica dessa arquitetura só poderá ser declarada após contratos reconciliados, implementação, testes, persistência e integração comprovadas.


---

## 19. Núcleo relacional 6(3)×(1)2 — especificação conceitual provisória

### 19.1 Identidade do núcleo

O modelo proposto pelo CC–RO descreve seis identidades organizadas em três núcleos duais, cuja relação participa de uma unidade triúna. A notação **6(3)×(1)2** é preservada como notação estrutural recebida do projeto; sua álgebra formal ainda não está definida. Portanto, ela não deve ser convertida em fórmula matemática executável, cardinalidade de serviços ou topologia de seis módulos.

| Núcleo dual | Identidades preservadas | Correspondência predominante no modelo | Questão investigada |
|---|---|---|---|
| B–S | Brahmā e Sarasvatī | Fundamento | O que torna possível e inteligível uma relação? |
| V–L | Viṣṇu e Lakṣmī | Princípio | O que orienta, nutre, sustenta e aprofunda a relação? |
| Ś–Ś | Śiva e Śakti | Lei e Regra | Que regularidades, limites, transições e manifestações situadas configuram a relação? |

As correspondências são predominantes, não exclusivas. Cada núcleo também contém fundamento, princípio, lei, regra, relação e fruto próprios. Os três núcleos são simultâneos, recursivos e mutuamente condicionantes; não são três etapas cronológicas nem três serviços independentes.

A unidade não apaga as seis identidades. A dualidade não elimina o vínculo. O terceiro relacional não é uma identidade adicional imposta: é a relação/fruto emergente que pode surgir entre polos preservados. A expressão “um, três e dois” é uma descrição metafísica/estrutural do projeto, não uma alteração da aritmética comum.

### 19.2 Relações entre os três núcleos

As relações abaixo são hipóteses estruturais de trabalho. Seus frutos precisam ser avaliados em casos concretos; não são conclusões universais já demonstradas.

- **B–S ↔ V–L:** quando a possibilidade/inteligibilidade se relaciona com a orientação/sustentação, pode emergir uma relação com sentido, continuidade e direção. Falhas contrastantes: possibilidade sem sustentação; manutenção sem fundamento inteligível.
- **V–L ↔ Ś–Ś:** quando orientação e cuidado se relacionam com regularidades, limites e transformação, pode emergir manifestação contextualizada e proporcional. Falhas contrastantes: rigidez normativa sem cuidado; cuidado sem limites ou responsabilidade.
- **Ś–Ś ↔ B–S:** quando manifestação e transformação retornam ao fundamento, podem revelar pressupostos, possibilidades e condições antes não percebidas, renovando a inteligibilidade. Falhas contrastantes: dissolução sem renovação; apego a uma configuração que já não responde ao contexto.
- **B–S ↔ V–L ↔ Ś–Ś:** a relação conjunta pode produzir um sistema, ação, organismo, decisão ou outro fruto manifestado. O fruto não é a regra: é o resultado que permite investigar se os fundamentos, princípios, leis, regras e condições relacionais foram adequados.

A investigação deve preservar a pergunta “que relação está sendo formada, sob quais condições e com que fruto?”. Não se deve reduzir o modelo a criação–preservação–destruição, nem atribuir a cada identidade uma função exclusiva.

### 19.3 Limite epistemológico e teológico

Esta é a síntese metafísica/estrutural do projeto. As tradições hindus possuem escolas, narrativas e relações entre divindades que variam; o documento não declara esta síntese como a única teologia hindu, nem converte suas correspondências em fatos científicos. A distinção entre fonte tradicional, interpretação do projeto, hipótese estrutural e requisito técnico deve permanecer explícita.

## 20. Fundamento, Princípio, Lei, Regra, Relação e Fruto

### 20.1 Definições de trabalho

- **Fundamento:** condição sustentadora e constitutiva que torna possível uma relação e sua inteligibilidade. Não é necessariamente um primeiro evento temporal, uma frase, um objetivo ou uma peça isolada. No modelo em estudo, B–S é o primeiro núcleo investigado para compreender essa condição.
- **Princípio:** orientação estruturante que dá direção e coerência à relação, orientando como ela pode ser estabelecida, nutrida e aprofundada. No modelo em estudo, V–L é a correspondência predominante.
- **Lei:** pode significar regularidade ou necessidade de um domínio (natural, lógica, biológica, sistêmica etc.) e também norma jurídica formal. Esses sentidos não devem ser confundidos.
- **Regra:** formulação operacional/contextual que orienta uma ação, decisão, procedimento ou limite sob determinadas condições. Uma regra pode expressar um princípio e respeitar leis relevantes, mas não é automaticamente uma lei universal.
- **Relação:** processo contextual entre identidades preservadas, com condições, interfaces, dependências, temporalidade, assimetrias e efeitos. Não é um adorno acrescentado depois dos participantes.
- **Fruto:** resultado/efeito emergente da relação. Pode ser benéfico, adverso, misto, neutro ou desconhecido. É evidência e fonte de feedback, não sinônimo de regra, princípio ou lei.

### 20.2 A relação entre as categorias é recursiva

A leitura de dependência pode ser expressa como fundamento → princípio → leis relevantes → regra situada → ação → fruto. Essa é uma trilha de análise, não uma cadeia unidirecional fechada. Na operação viva, os efeitos retornam e podem exigir revisão da regra, da interpretação da lei, da aplicação do princípio ou da compreensão do fundamento. O fruto não reescreve automaticamente o fundamento nem prova sozinho a causa que o produziu.

### 20.3 Sentidos de Lei a manter distintos

1. **Natural/física:** regularidades e relações do mundo físico, investigadas por modelos e evidências; não dependem de legislação humana.
2. **Biológica/fisiológica:** restrições, mecanismos e regularidades de organismos e sistemas vivos.
3. **Química:** relações e regularidades de transformação da matéria.
4. **Lógica/matemática:** relações formais e consequências derivadas de axiomas/definições.
5. **Informacional/computacional:** invariantes, limites, protocolos e propriedades de sistemas de informação.
6. **Sistêmica/relacional:** dependências e restrições que emergem da organização e das interações de um sistema.
7. **Causal:** relações causais investigadas por mecanismo, temporalidade, condições, alternativas e evidência; não equivale a mera sucessão ou correlação.
8. **Ética/normativa:** deveres e critérios de responsabilidade, cujo fundamento e autoridade precisam ser explicitados.
9. **Contratual/institucional:** obrigações assumidas por partes sob um acordo válido e seu contexto.
10. **Jurídica:** norma obrigatória, escrita e formal, criada por autoridade competente.

**Definição jurídica a preservar literalmente no SOUL:** “É uma norma obrigatória, escrita e formal, criada por uma autoridade competente. Serve para garantir o cumprimento dos princípios na prática, prevendo punições para quem a descumprir.”

A definição acima é a camada jurídico-formal. Não deve ser usada para afirmar que gravidade, leis biológicas ou leis lógicas foram criadas por autoridade humana. Nem toda regra contextual tem sanção; nem toda regularidade natural é uma norma escrita.

## 21. Causa, efeito e responsabilidade relacional

Toda alegação causal relevante deve reconstruir, na medida possível:

1. evento/ação antecedente;
2. condições iniciais e contexto;
3. participantes e estados relevantes;
4. mecanismo ou mediação proposta;
5. sequência temporal e possíveis atrasos;
6. efeito observado e sua medida;
7. explicações alternativas, confundidores e limites;
8. grau de atribuição causal;
9. consequências indiretas, cumulativas e distributivas;
10. feedback e mudanças posteriores.

Correlação, sucessão temporal, reprodução e contribuição não provam, isoladamente, causalidade suficiente. Uma relação pode ter múltiplas causas, ciclos de feedback e efeitos emergentes. A causalidade deve ser graduada conforme o domínio e a evidência; não se deve forçar determinismo onde há incerteza.

No CC–RO, a pergunta não é apenas “qual foi o resultado?”, mas “que relação o produziu, sob quais condições, por quais mecanismos e com que consequências?”. Se a consequência revelar dano, conter o dano precede qualquer tentativa de metabolização. Acolher o dado não significa manter a condição nociva.

## 22. Regra de especificação progressiva e passagem do simples ao complexo

### 22.1 Regra candidata SP-01 — especificar antes de compor

Antes de integrar um objeto a uma estrutura mais complexa, registrar, no nível adequado:

- identidade e nome estável;
- definição e fonte;
- propriedades e estados;
- fronteira/escopo;
- interfaces e entradas/saídas;
- dependências e relações;
- invariantes e limites;
- condições de mudança;
- evidências e incertezas;
- versão e proveniência.

Uma definição inicial pode ser parcial, mas sua parcialidade deve estar declarada. Especificar não significa congelar a identidade: significa tornar explícito o que se conhece, o que ainda falta e o que não pode ser inferido.

### 22.2 Regra candidata SP-02 — composição crescente sem perda de identidade

A passagem do simples ao complexo deve ser demonstrada por relações e composição, não presumida por uma figura ou nome:

**unidade identificável → interação → padrão recorrente → subsistema → sistema integrado → sistemas acoplados → organização emergente.**

Cada transição exige:
- identificar quais unidades participam;
- preservar suas identidades e propriedades relevantes;
- descrever interfaces e dependências;
- demonstrar quais propriedades surgem da relação;
- verificar limites, falhas e efeitos;
- atualizar a especificação sem apagar versões anteriores.

A progressão pode conter ramificações, retornos, ritmos distintos e caminhos não lineares. Nem todo conjunto de componentes forma um sistema integrado; proximidade ou sobreposição visual não prova integração funcional.

### 22.3 Aplicação ao desenvolvimento biológico

O zigoto/óvulo fecundado permanece como primeiro degrau simbólico da Escada de Jacó conforme o corpus CC–RO. Isso não significa que o zigoto, isoladamente, contenha uma explicação simples e completa do organismo adulto. O desenvolvimento envolve regulação gênica, sinalização celular, diferenciação, morfogênese, organização tecidual, fisiologia, interação ambiental e processos em múltiplas escalas. Cada camada depende de relações entre componentes e condições.

A expressão “ser dual, triúno e interdimensional” pode permanecer como hipótese metafísica/organizacional do projeto. Para qualquer tradução científica ou computacional, cada dimensão precisa de definição, variável ou observável, escala, mecanismo e critério de validação. Não se deve apresentar a expressão como fato científico medido sem essa operacionalização.

## 23. Catálogo de fundamentos e princípios — proposta aditiva, não canonização

Os itens abaixo são um catálogo de trabalho para a integração SOUL. Os prefixos FND-SOUL-CAND e PRN-SOUL-CAND evitam colisão com os P01–P16 e com registros históricos do CC–RO. Não substituem os textos originais nem alegam que uma lista histórica de dez fundamentos, dezoito princípios e doze regras já esteja integralmente recuperada.

### 23.1 Fundamentos candidatos

| ID | Formulação de trabalho |
|---|---|
| FND-SOUL-CAND-01 | Fundamento relacional: uma relação tem condições constitutivas; não se explica o fruto isolando-o de sua genealogia relacional. |
| FND-SOUL-CAND-02 | Identidade e diferença: participantes preservam singularidade mesmo quando relacionados. |
| FND-SOUL-CAND-03 | Possibilidade e inteligibilidade: investigar o que torna uma relação possível e compreensível. |
| FND-SOUL-CAND-04 | Contexto e fronteira: toda relação precisa ser situada em condições, escopo e limites. |
| FND-SOUL-CAND-05 | Proveniência: toda afirmação, transformação e decisão tem origem e histórico rastreáveis. |
| FND-SOUL-CAND-06 | 3×1 relacional: polos distintos, vínculo e fruto emergente são dimensões conectadas, sem fusão conceitual. |
| FND-SOUL-CAND-07 | Simultaneidade e recursão: processos podem coexistir e retroalimentar-se sem fila temporal rígida. |
| FND-SOUL-CAND-08 | Continuidade cumulativa: evolução acrescenta camadas preservando genealogia e histórico. |
| FND-SOUL-CAND-09 | Manifestação e fruto: intenção, regra, execução, efeito e evidência são categorias distintas. |
| FND-SOUL-CAND-10 | Revisabilidade: toda compreensão permanece aberta à correção proporcional à evidência e ao domínio. |

### 23.2 Princípios candidatos

| ID | Formulação de trabalho |
|---|---|
| PRN-SOUL-CAND-01 | Reciprocidade CC–RO: cada capacidade examina e é examinada pela outra. |
| PRN-SOUL-CAND-02 | Não separação ontológica não elimina distinção analítica. |
| PRN-SOUL-CAND-03 | Preservar identidades, diferenças e fontes. |
| PRN-SOUL-CAND-04 | Acolher antes de julgar; acolhimento não equivale a validar ou executar. |
| PRN-SOUL-CAND-05 | Classificar antes de metabolizar ou transmutar. |
| PRN-SOUL-CAND-06 | Investigar causalidade contextual e alternativas. |
| PRN-SOUL-CAND-07 | Exigir evidência proporcional à natureza da alegação. |
| PRN-SOUL-CAND-08 | Não confundir fruto, regra, lei, princípio e fundamento. |
| PRN-SOUL-CAND-09 | Evolução não destrutiva, com mudança mínima e reversibilidade. |
| PRN-SOUL-CAND-10 | Preservar proveniência, versões e conflitos até reconciliação. |
| PRN-SOUL-CAND-11 | Reconhecer simultaneidade sem impor sincronização fictícia. |
| PRN-SOUL-CAND-12 | Investigar escalas e níveis sem saltos de inferência. |
| PRN-SOUL-CAND-13 | Especificar identidades e interfaces antes de compor sistemas. |
| PRN-SOUL-CAND-14 | Executar somente com autorização, segurança e escopo válidos. |
| PRN-SOUL-CAND-15 | Reparar e conter de modo proporcional ao risco e à irreversibilidade. |
| PRN-SOUL-CAND-16 | Revisar conclusões quando premissas, evidências ou condições mudarem. |
| PRN-SOUL-CAND-17 | Respeitar fé e sentido espiritual sem impor crença nem convertê-los automaticamente em prova empírica. |
| PRN-SOUL-CAND-18 | Autoauditar avaliador, método, critérios, instrumentos e efeitos da própria auditoria. |

Esses candidatos precisam ser reconciliados com P01–P16, RGs, documentos fundadores e PRs existentes. Não devem ser importados como novos IDs canônicos sem crosswalk.

## 24. Regras operacionais candidatas para o núcleo SOUL

As doze regras abaixo são uma camada operacional candidata da integração, não substituem as 127 posições RG existentes.

| ID | Regra operacional candidata | Controle/evidência esperada |
|---|---|---|
| R-SOUL-CAND-01 | Receber e registrar toda entrada pertinente antes de descartá-la por novidade ou conflito. | Origem, escopo e motivo de bloqueio/rejeição registrados. |
| R-SOUL-CAND-02 | Identificar participantes, identidades, estados e autoridades. | IDs, tipos, versões e ownership explícitos. |
| R-SOUL-CAND-03 | Classificar o conteúdo e seu estado epistemológico. | Fato, fonte tradicional, interpretação, hipótese, analogia ou desconhecido. |
| R-SOUL-CAND-04 | Mapear a relação antes de atribuir significado ou causalidade. | Contexto, interfaces, condições, temporalidade e dependências. |
| R-SOUL-CAND-05 | Especificar o objeto antes de compô-lo em estrutura mais complexa. | Definição, propriedades, fronteira, interfaces e invariantes. |
| R-SOUL-CAND-06 | Escalar do simples ao complexo somente por composição e relações demonstráveis. | Manifesto de unidades, interações, subsistemas e propriedades emergentes. |
| R-SOUL-CAND-07 | Distinguir fundamento, princípio, lei, regra, ação, fruto e evidência. | Tipos separados no registro e nas decisões. |
| R-SOUL-CAND-08 | Reconstruir a cadeia causal e declarar incerteza. | Condições, mecanismo, efeitos, alternativas e confiança. |
| R-SOUL-CAND-09 | Decidir entre reutilizar, melhorar, fundir, criar, conter, rejeitar ou não agir. | Justificativa, autoridade, risco e diff mínimo. |
| R-SOUL-CAND-10 | Executar somente ações autorizadas e seguras. | Permissão, idempotência, limites e resultado real. |
| R-SOUL-CAND-11 | Avaliar frutos e efeitos sem promover resultado em regra automaticamente. | Evidência, efeitos imediatos/diferidos e classificação do fruto. |
| R-SOUL-CAND-12 | Retroalimentar o sistema, reauditar camadas afetadas e preservar a genealogia. | Registro de mudança, impacto, versão, teste e read-back. |

## 25. Operação contínua: início, meio e fim de cada aplicação

O CC–RO deve estar disponível transversalmente em qualquer ponto do ciclo do SOUL. Cada evento relevante pode iniciar uma passagem; não é necessário esperar o encerramento de um lote ou conversa. A aplicação pode ocorrer durante ingestão, recuperação, planejamento, execução, validação, persistência, monitoramento ou governança.

Para auditabilidade, cada passagem tem um início, desenvolvimento e fechamento operacional:

- **Início — acolhimento e identificação:** receber, preservar origem, identificar o que chegou, escopo, participantes e risco. Não significa confiar ou executar.
- **Desenvolvimento — compreensão e metabolismo:** investigar contexto, distinções, relações, fundamentos, princípios, leis, regras, causas, efeitos e alternativas; aplicar CC×CC, RO×RO, CC×RO e RO×CC.
- **Fechamento — manifestação e retorno:** produzir resposta/decisão autorizada ou justificar não ação; observar o fruto; verificar efeitos; persistir somente o necessário; encaminhar aprendizado e pendências.

O fechamento de uma passagem não fecha o Campo. O fruto de uma passagem pode abrir outra imediatamente. A profundidade pode ser proporcional à relevância, risco, novidade e irreversibilidade; a obrigação de reconhecer o evento e manter proveniência não depende de análise máxima em toda operação.

### 25.1 Autoaplicação recursiva obrigatória

- **CC×CC:** auditar as próprias definições, seleção de contexto, fontes, inferências, omissões, escalas e limites.
- **RO×RO:** auditar como acolhe, metaboliza, corrige, contém e aprende; verificar se sua autoimunização não virou dogmatismo.
- **CC×RO:** o CC examina o que a RO metaboliza; a RO examina exclusões, rigidez, fragmentação e efeitos do CC.
- **RO×CC:** a RO acolhe e transforma os findings do CC; o CC reexamina o resultado e verifica se a transformação preservou identidade, verdade e proveniência.

A autoauditoria técnica examina contexto acessível, estado observável, artefatos e evidências. Não autoriza afirmar introspecção subjetiva, consciência fenomenal ou acesso a estados que o agente não consegue observar.

### 25.2 Autoimunização sem rejeitar crítica

O mecanismo de defesa deve detectar corrupção, abuso, injeção maliciosa, violação de escopo, inconsistência, regressão e dano. Dissenso, diferença, erro honesto, crítica ou hipótese concorrente não são ataques por padrão. A imunidade precisa de revisão, falsos positivos, reversibilidade e critérios explícitos. Acolher tudo para investigação não implica executar tudo.

## 26. Crosswalk documental e estado honesto dos inventários

### 26.1 Registros existentes recuperados

| Fonte | Estado observado | O que pode ser afirmado |
|---|---|---|
| Repositório CC–RO, data/rules.index.json | REAL, índice consultado | 127 identificadores RG computados; 121 não bloqueados; seis bloqueados; nenhuma execução semântica global confirmada no índice. |
| data/tocha.v0.json | REAL, registro consultado | Conflitos de contagem: 126 declarados vs. 127 computados; quatro bloqueados declarados vs. seis IDs bloqueados. |
| docs/MAPA-FUNDADOR-RECEBIDO.md | REAL, documento consultado; fonte parcial | Definições parciais de CC/RO, inventário de prompts e resumos RG; declara não ser transcrição integral. |
| PR #179 / este documento | REAL, draft aberto | Arquitetura documental transversal; não implementada em runtime. |

### 26.2 O que não deve ser confundido

- Os 127 identificadores RG não são 127 regras integralmente especificadas.
- Os 121 registros não bloqueados ainda estão resumidos em uma linha e marcados NAO_EXECUTADA no índice consultado.
- RG-31, RG-32, RG-99, RG-100, RG-101 e RG-102 permanecem bloqueadas por formulação integral ausente.
- O mapa fundador recuperado é parcial e não substitui os documentos originais.
- A referência histórica a dez fundamentos, dezoito princípios e doze regras operacionais não autoriza reconstruir suas formulações como se fossem fonte literal. O catálogo candidato das seções 23–24 é uma proposta aditiva para reconciliação, não recuperação do original.
- Não renumerar, sobrescrever ou declarar canônico nenhum candidato antes do crosswalk com a fonte original, P01–P16, RGs, PRs e dependências.

### 26.3 Ações documentais e técnicas seguintes

1. Recuperar a fonte fundadora integral e reconciliar a lista original de fundamentos, princípios, leis e regras.
2. Fazer crosswalk de cada item candidato com P01–P16 e RG-00–RG-126, preservando IDs e colisões.
3. Resolver as contagens e recuperar as seis formulações RG bloqueadas.
4. Identificar as regras aplicáveis a cada núcleo, contrato e fase SARA; registrar aplicabilidade, não aplicabilidade justificada, bloqueio e evidência.
5. Transformar as regras aprovadas em critérios verificáveis e testes por alvo, sem declarar execução por mera inclusão em fila.
6. Só então propor adaptadores/runtime no proprietário correto, com contrato, testes, rollback e read-back.

**Estado desta revisão:** REAL — fontes existentes consultadas e este adendo especificado; PROPOSTO — núcleo relacional, catálogo candidato, regras de especificação/complexidade e ciclo contínuo; BLOQUEADO — canonização dos inventários históricos e implementação de runtime até reconciliação dos contratos e fontes; NÃO EXECUTADO — testes de software e ciclos semânticos por alvo.


## 27. Auditoria federada do estado atual — 2026-12-27

Esta seção é um snapshot de proveniência, não uma afirmação de que os componentes estão integrados. Os commits atuais foram identificados no branch principal de cada repositório e comparados com os sourceRefs declarados no manifesto/crosswalk.

### 27.1 SourceRefs do manifesto

O manifesto declara que sourceRefs externos são afirmações exatas do HEAD principal. As referências abaixo ainda apontam para commits anteriores:

| Componente | SourceRef registrado | HEAD atual identificado | Defasagem |
|---|---|---|---:|
| N01 | bba43a8 | da36c41 | 37 commits |
| N02 | b8c681e | 1fec2ee | 22 commits |
| N03 | 7a56c4d | 3325cfa | 83 commits |
| N04 | 2bc605a | 34bf30c | 41 commits |
| N05 | 3bce0da | b631a01 | 34 commits |
| N06 | 17c46a0 | 8ea114b | 168 commits |
| SARA, no crosswalk CC–RO | 2da3c96 | bad23bf | 21 commits |
| N07 | release-identity:self | c4582f1 | Política própria de identidade do repositório |

O campo SARA também aparece em transversal.SARA do manifesto. O verificador scripts/verify-soul-mainline-refs.mjs existe, mas soul-mainline-source-ref-integrity.yml está configurado para workflow_dispatch. Portanto, a defasagem não é corrigida nem bloqueada automaticamente por push/PR. A PR #180 (fix/manifest: refresh exact SOUL source refs) foi aberta em Draft para atualizar esses sete sourceRefs; o main continua inalterado até revisão e merge, e o verificador oficial ainda não foi executado.

### 27.2 Estado real da continuidade SARA

- RegenerativeMemory tem persistência opcional/configurável; o ciclo chama persist_if_configured, mas a existência do módulo não prova que SARA_MEMORY_PATH esteja configurado em produção.
- DecisionTrace mantém uma cadeia local; a integração IPFS aparece como pendente.
- As PRs SARA #47, #48, #49 e #50 permanecem abertas. A PR #48 é especialmente relevante para a proposta de ledger durável.
- N01 HortaCore permanece process-local até a integração de backend durável; PR #111 continua aberta.
- Consequência: SARA é o proprietário arquitetural designado para continuidade, mas não declarar ainda uma autoridade de ledger durável operacional no SOUL.

### 27.3 Frentes de integração ainda não incorporadas

| Componente | Frente observada | Estado |
|---|---|---|
| N01 | PR #111 — HortaCore/continuidade | Aberta |
| N02 | PR #65 — adaptador RGO | Aberta, Draft |
| N03 | PR #23 — fronteira RGO | Aberta |
| N04 | PR #53 — proveniência de execução | Aberta, Draft |
| N05 | PR #55 — RGO Finding/retrieval | Aberta, Draft |
| N06 | PR #49 — gate de capacidade externa | Aberta, Draft |
| N07 | PRs #174, #175 e #178 — coordenação/federação | Abertas |
| N07 | PR #179 — esta arquitetura documental | Aberta, Draft |
| SARA | PRs #47–#50 — memória, ledger, testes e conectores | Abertas |
| CC–RO | PRs #10, #12, #13, #14 e #15 em cadeia; PR #11 em branch independente | Abertas, Draft |

Os workflows principais de N07 e o verificador de sourceRefs são manuais; N05 também tem fan-out automático pausado e N06 mantém a maior parte dos workflows principais em workflow_dispatch. Há uma workflow de reparo com gatilho de PR em N06, mas isso não equivale a CI integral do núcleo. Não inferir integração concluída a partir de PR aberto, capacidade declarada ou workflow manual não executado.

### 27.4 Estado do núcleo CC–RO em desenvolvimento

O PR #15 em divibisoul/campo-da-compreensao-regra-de-ouro está Draft/open, empilhado sobre a PR #14, HEAD 0d120c2b911d59b3e0260d16be375360b43bd647. O diff atual contém seis arquivos, 1667 adições e uma remoção. O artefato declarativo representa três núcleos duais, seis identidades, três relações internas, três relações cruzadas, um campo operacional CC–RO e os quatro modos CCxCC, ROxRO, CCxRO e ROxCC. As referências de fonte do artefato coincidem com os Git blob SHA-1 dos três arquivos desta branch. Os fruit_ref permanecem NOT_OBSERVED/INDETERMINATE e os modos NOT_RUN.

horizon.py contém um preflight e um validador de ciclo que bloqueiam resultados quando o modelo ou sua proveniência falha, mas engine_v2.py não importa nem chama esse módulo. O código valida resultados recebidos; não executa por si só o raciocínio CC/RO nem chama os peers. Portanto é uma implementação isolada em branch, não integração no motor/CLI. O workflow não executa automaticamente para esta PR porque seu destino é a branch da PR #14, não main. A execução anterior #435 aprovou 117 testes no SHA 325ab68; é anterior ao HEAD atual e não prova a HEAD 0d120c2. Não há CI na HEAD atual.

### 27.5 Inventário RG: duas versões não equivalentes

- O índice não versionado consultado anteriormente contém 127 identificadores.
- data/rules.index.v1.json no main contém 149 identificadores computados, enquanto reported_count_latest declara 148.
- O índice v1 informa cycle_executed_count = 0, seis formulações canônicas ausentes (RG-31, RG-32, RG-99, RG-100, RG-101 e RG-102) e IDs ausentes RG-135 a RG-138.
- Preservar as genealogias e conflitos. Não escolher um número, renumerar ou apagar registros sem migração explícita e evidência.

### 27.6 Decisões operacionais decorrentes

1. Revisar e executar o verificador oficial da PR #180, que propõe atualizar os sourceRefs externos do manifesto SOUL, sem alterar silenciosamente o histórico.
2. Reconciliar o contrato de fruto da PR #11 com o preflight e o horizonte da PR #15; não criar ledger paralelo.
3. Confirmar persistência SARA com configuração real, write/read-back, restart recovery, integridade e restore antes de atribuir autoridade operacional durável.
4. Só depois definir o contrato de adapter CC–RO para N01–N07/SARA, respeitando os PRs e owners já existentes.
5. Executar os workflows no HEAD exato e registrar resultados antes de promover qualquer estado de STRUCTURAL para TESTED ou INTEGRATED.

**Estado do snapshot:** REAL — branches, PRs, commits e arquivos consultados; PROPOSTO — integração transversal CC–RO; BLOQUEADO — refresh de sourceRefs, prova de ledger durável e adaptadores distribuídos; NÃO EXECUTADO — merge, deploy e E2E federado.


## 28. Crosswalk de contratos existentes — sem duplicação de ownership

A integração do núcleo CC–RO deve referenciar os contratos que já pertencem aos núcleos. Os contratos abaixo foram lidos nas branches das PRs abertas; isso demonstra o conteúdo proposto nessas branches, não que já estejam incorporados ao main ou em runtime.

| Componente/contrato | Estado e propriedade observados | Relação correta com CC–RO | Limite que não deve ser ultrapassado |
|---|---|---|---|
| N01 HortaCore / RgoHortaCore | PR #111 aberta. O receipt declara persisted=false, durable=false, storedInMemory=true e storage_scope=PROCESS_LOCAL. | Pode receber eventos/estágios correlacionados e referências de auditoria. | Não tratar HortaCore como ledger durável nem autoridade de continuidade. |
| N02 RgoFinding v1.0.0 | PR #65 aberta, com validator e fixture de envelope canônico N07. | Registrar findings de falha, correção, evidência e proveniência quando uma relação produzir um resultado adverso/actionable. | RgoFinding não é sinônimo de fruto relacional genérico. Não converter todo fruto em falha. |
| N03 RgoFinding v1.0.0 | PR #23 aberta; o validator observado é menos estrito que N02/N05 quanto a timestamp e enums. | Adaptador futuro deve preservar a mesma semântica e envelope canônico. | Não declarar paridade completa enquanto as diferenças de validação permanecerem. |
| N04 ToolExecutionEvidence | PR #53 aberta. Observações declaram evidence_scope=PROCESS_LOCAL; observer é opcional e falhas do observer são contabilizadas. | Pode fornecer evidência de execução para um relation_ref/rule_ref correlacionado, mediante extensão explícita e compatível. | Evidência process-local não comprova persistência, e o contrato atual não declara campos CC–RO específicos. |
| N05 RgoFinding v1.0.0 | PR #55 aberta, com validator e fixture de paridade com o envelope N07. | Mesmo papel de N02 no domínio de retrieval/findings. | Não criar um segundo formato de finding para CC–RO; preservar o envelope canônico e extensões compatíveis. |
| N06 ExecutionPolicy / ExternalCapabilitySources | PR #49 aberta. O despacho externo exige sourceId canônico de N02 e rejeita capability fornecida pelo chamador quando diverge. | Uma regra CC–RO que solicite capacidade externa deve passar pelo gate de autorização já existente. | O núcleo CC–RO não concede permissões nem contorna N06. |
| SARA ContinuityLedger | PR #48 aberta. O ledger declara ser índice append-only sobre RegenerativeMemory existente, sem banco paralelo; sua durabilidade depende do armazenamento subjacente e da configuração. | Persistir continuidade e recuperação de registros CC–RO por meio do owner SARA, após integração e prova de read-back/recovery. | Não criar um segundo memory store no CC–RO; não declarar persistência durável apenas porque o ledger foi definido. |
| N07 ContinuityPreflight | PR #175 aberta. O preflight recupera escopo de SARA antes do roteamento; quando continuidade é obrigatória, bloqueia PROCESS_LOCAL_NOT_DURABLE. | Compor governança semântica CC–RO com recuperação de continuidade N07/SARA. | O preflight N07 não substitui a validação semântica CC–RO; o preflight CC–RO não substitui escopo, recuperação ou durabilidade SARA. |

### 28.1 Distinções que o adapter deve preservar

1. **RGO Finding ≠ fruto relacional.** RGO Finding é um envelope de finding/falha/ação/evidência. Fruto pode ser benéfico, adverso, misto, neutro ou indeterminado; só alguns frutos podem gerar um finding acionável.
2. **ToolExecutionEvidence ≠ prova durável.** Uma observação de execução process-local comprova, no máximo, que o wrapper observou um resultado naquela execução. Persistência exige outro contrato e read-back.
3. **HortaCore process-local ≠ SARA ContinuityLedger.** O receipt de N01 declara explicitamente não durável. O ledger SARA é a autoridade arquitetural designada, mas PR #48 e os testes de persistência ainda precisam ser incorporados e executados.
4. **N07 continuity preflight ≠ CC–RO relational preflight.** O primeiro recupera trabalho por escopo e testa durabilidade; o segundo valida a estrutura relacional, as fontes e a coerência dos contratos semânticos.
5. **N06 autorização ≠ CC–RO regra.** O CC–RO pode declarar precondições e efeito pretendido; N06 continua dono da decisão de autorização de capacidade externa.
6. **SARA não deve receber um segundo ledger concorrente.** O horizonte CC–RO pode preservar o registro hash-chained de seu ciclo sem se declarar a memória geral do SOUL.

### 28.2 Composição futura, sem afirmar sequência já implantada

Os componentes podem ser correlacionados por IDs e proveniência, preservando seus owners: o núcleo CC–RO valida o modelo e a regra situada; N07/SARA recuperam continuidade sob escopo; N06 autoriza capacidade externa; N04 observa execução; N01 pode registrar estado process-local; N02/N05/N03 emitem findings quando houver falha ou ação corretiva pertinente; o horizonte existente registra o ciclo e seus frutos quando observados.

Essa composição é um crosswalk arquitetural, não um fluxo runtime já conectado. A ordem efetiva depende dos contratos, dos gatilhos e das condições de cada operação; não transforma os três núcleos divinos em etapas cronológicas.

### 28.3 Contrato mínimo proposto para o futuro adapter

O adapter CC–RO deverá transportar referências, não duplicar dados nem mudar a semântica dos owners:
- relation_ref, foundation_ref, principle_ref, law_ref, situated_rule_ref;
- fruit_ref, fruit_status, fruit_classification — separados do finding e do rule;
- correlation_id, trace_id, source_ref, evidence_refs;
- estados epistemológicos e estados de engenharia separados;
- owner de persistência explícito (SARA quando integrado), escopo e política de recuperação;
- estado de autorização produzido por N06, nunca inferido pelo CC–RO;
- resultados de execução de N04 sem promovê-los automaticamente a duráveis.

Até os contratos N01–N07/SARA serem reconciliados e suas PRs incorporadas, este adapter permanece PROJETADO, não implementado.


## 29. Reconciliacão do grafo de branches e correções de continuidade — 2026-12-27

- PRs CC–RO #16 e #17 contêm os mesmos blobs de manifestation.py e test_manifestation_capability.py; a #17 não está atualizada sobre a HEAD atual da #15. PR #18 deriva da #17. As três branches divergem da HEAD atual da #15; qualquer integração deve ocorrer em branch sucessora, preservando as originais.
- manifestation.py ainda permite promoção por evidência de hash sem vínculo semântico suficiente entre evidência, artifact_id, teste e runtime. Histórico inválido também não deve ser silenciosamente substituído por lista vazia.
- PR #18 acrescenta 39 alvos propostos (19 órgãos, 14 slots T01–T14 e 6 slots de classe). A referência data/manifestations.v6.json dos 19 órgãos não foi encontrada; não promover esses órgãos como fonte verificada.
- A PR #181 contém o relatório forense e o schema CC–RO v0.2 aditivo: docs/CCRO_SOUL_FORENSIC_AUDIT_EXECUTION_PLAN_2026-12-27.md e contracts/ccro-cycle.schema.v0.2.json. #179 permanece o crosswalk federado de ownership; #181 é o contrato/auditoria mestre.
- SARA #48 teve 191 testes aprovados e 3 falhos. A #50 é branch irmã e não está incorporada à #48.
- N07 #178 recebeu hardening para exigir recovery completo, integridade e prova vinculada para DURABLE_VERIFIED; o primeiro CI falhou somente no gofmt, corrigido depois, mas a HEAD 40ef238 ainda aguarda nova execução.
- Nenhum merge, deploy ou runtime distribuído é declarado.


## 30. Integração do preflight ao motor principal — PR #19

A PR #19 no repositório CC–RO é uma branch sucessora da #15 e consolida a cadeia #12–#15 para CI contra main. Ela conecta o preflight relacional ao engine_v2.cycle antes de qualquer escrita de runtime ou criação da fila. Falha de modelo/proveniência retorna BLOCKED_RELATIONAL_CORE_PREFLIGHT, cycle_executed=false e NOT_ENQUEUED. O caminho do modelo é confinado ao diretório data/.

A PR #19 está Draft/open, HEAD de código validada 71bb01478547d5b03993973265726c20051eb71e, com 52 arquivos no diff por incluir a cadeia herdada; workflow CCRO Cycle Engine Tests 52058524629 SUCCESS, 150 testes. Esta é integração de preflight estrutural, não execução semântica dos 364 alvos nem integração distribuída N01–N07/SARA. O modelo 1.2.0 inclui FAITH_RELATION/FAITH_AS_REGRA_DE_OURO como USER_MODEL_PREMISE, com fruto não observado.
