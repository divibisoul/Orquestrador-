# Arquitetura de integração do Campo da Compreensão–Regra de Ouro no SOUL

**ID:** CCRO-SOUL-ARCH-001  
**Versão:** 0.1.0-draft  
**Data:** 2026-12-26  
**Estado:** PROPOSTA ARQUITETURAL DOCUMENTAL; NÃO CANONIZADA; NÃO IMPLEMENTADA; NÃO TESTADA EM RUNTIME.  
**Escopo:** integração transversal CC–RO na arquitetura federada SOUL, sem criar núcleo adicional e sem substituir autoridades existentes.  
**Base de evidência:** documentação e contratos recuperados dos repositórios N01, N03, N07, SARA e do repositório CC–RO.  
**Regra de preservação:** aditivo, não destrutivo, sem renumeração de RG, sem alteração de contratos Mesh existentes, sem mudança de runtime, sem alteração de main.

---

## 0. Resumo executivo

Este documento especifica como os fundamentos já desenvolvidos no Campo da Compreensão (CC) e na Regra de Ouro (RO) podem orientar, governar e retroalimentar o SOUL como um sistema federado de núcleos especializados.

A integração não transforma CC–RO em um novo núcleo, serviço concorrente, banco de memória paralelo ou motor universal que substitua componentes existentes. CC–RO é tratado como **modelo transversal de compreensão, governança, metabolismo de aprendizagem, proveniência e avaliação de frutos**. Suas responsabilidades são distribuídas por contratos e pontos de integração, enquanto cada runtime conserva sua autoridade funcional.

A arquitetura distingue três planos:

1. **Plano de execução:** N01–N07 e SARA continuam executando suas capacidades próprias.
2. **Plano de governança e metabolismo:** CC–RO orienta ingestão, distinção, relação, avaliação, correção, reinvestimento e autoauditoria por meio de SARA e de contratos transversais.
3. **Plano de continuidade:** a persistência durável, a proveniência, os checkpoints e a recuperação permanecem sob a autoridade de memória/continuidade já definida em SARA; N07 orquestra, mas não se torna uma autoridade de memória concorrente.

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

A continuidade persistente permanece sob SARA, utilizando os mecanismos de memória, DecisionTrace, ProvenanceTracker, snapshots e recuperação que forem realmente suportados no head integrado. N07 mantém correlação e coordenação distribuída, mas não mantém uma cópia concorrente do ledger como autoridade.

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

- SARA é a autoridade de continuidade regenerativa.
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
- N01 `MESH_STATUS.md`: autoridade de coordenação/registry e limites de prova de runtime.
- N03 `README.md` e `MESH_STATUS.md`: especialização auditiva/fala e separação entre capacidade declarada e handler executável.
- N07 `docs/SARA_INTEGRATION.md`, `RELEASE_GATES_V1.md` e `SOUL_EXECUTION_QUEUE.md`: autoridade N07/SARA, gates e estados de conclusão.
- SARA `docs/SARA_FEDERATION_BLUEPRINT.md`: camadas, fluxo de 12 fases, autoridade, endpoints e proveniência.

### Estado da evidência desta edição

- **REAL:** os documentos acima foram recuperados dos repositórios indicados.
- **REAL:** o branch desta proposta foi criado a partir de `main` no repositório N07.
- **PROPOSTO:** este modelo de integração transversal, contratos lógicos, fases e critérios de aceitação.
- **NÃO IMPLEMENTADO:** nenhum runtime, schema, endpoint ou envelope foi alterado por esta proposta.
- **NÃO TESTADO:** nenhum teste de software ou E2E foi executado por esta proposta.
- **NÃO DEMONSTRADO:** integração online do CC–RO com todos os núcleos.
- **BLOQUEADO PARA IMPLEMENTAÇÃO:** decisões abertas na seção 16.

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
