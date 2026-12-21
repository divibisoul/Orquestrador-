# SOUL / Aeternum — Blueprint de Federação de Agentes Especialistas

**Estado:** PROJETADO — especificação inicial, não prova de execução  
**Escopo:** 1 coordenador federado + 10 agentes especialistas (11 papéis lógicos)  
**Autoridade de orquestração:** N07  
**Autoridade de auditoria, regeneração e governança:** SARA  
**Protocolo de comunicação:** contrato canônico `soul-mesh/1`, versão `1.1.0`

## 1. Objetivo e decisões de arquitetura

Este blueprint amplia a arquitetura residente já documentada sem criar um segundo plano de controle, um novo barramento concorrente ou um novo núcleo N08.

Decisões obrigatórias:

1. N07 continua sendo a autoridade de descoberta, roteamento, delegação, execução federada, correlação e computação paralela.
2. N01–N06 continuam donos de suas capacidades nativas. Um agente especialista não pode assumir a capacidade de outro núcleo.
3. SARA continua transversal e conserva a autoridade sobre auditoria, ética, memória regenerativa, proveniência, snapshots, rollback e governança.
4. Os especialistas são **workers lógicos com identidade, versão, escopo, capacidades, ferramentas e limites próprios**, hospedados nos runtimes existentes. O padrão é execução incorporada e sob demanda; não criar onze daemons residentes sem justificativa operacional.
5. As mensagens entre núcleos continuam usando o contrato Mesh existente. A identidade do agente vai no payload/metadata de agente; `source` e `target` continuam identificando núcleos.
6. Toda capacidade começa como `PROJECTED` ou `BLOCKED` até existir implementação, teste e evidência compatíveis. Registro ou prompt não equivale a execução.
7. Integração é aditiva. Não remover, substituir ou renomear agentes, capacidades, arquivos, contratos, branches ou históricos existentes.

## 2. Padrão acadêmico e epistemológico

O requisito de mestrado e doutorado será interpretado como **padrão de competência e de qualidade de pesquisa equivalente ao trabalho de pós-graduação stricto sensu e à investigação doutoral**. Agentes de IA não possuem diplomas, registro profissional ou experiência humana; portanto, nunca devem afirmar literalmente que são mestres, doutores, médicos, farmacêuticos ou pesquisadores humanos.

Cada perfil deverá conter:

- fundamentos equivalentes a uma formação de mestrado na área;
- especialização e profundidade de investigação equivalentes ao padrão doutoral;
- métodos de pesquisa, avaliação crítica, estatística e limites de inferência pertinentes à área;
- bibliografia-base e estratégia de atualização;
- testes de competência com casos conhecidos, casos ambíguos e casos adversariais;
- obrigação de distinguir evidência, hipótese, inferência, analogia e opinião;
- referências rastreáveis para afirmações externas e indicação explícita quando não houver fonte suficiente.

Formato epistemológico comum:

- `REAL`: observado ou executado com evidência verificável;
- `PROJECTED`: desenho ou capacidade proposta, ainda não comprovada em runtime;
- `BLOCKED`: depende de requisito, acesso, credencial ou evidência ausente;
- `UNMEASURABLE`: não há medida válida disponível.

Nenhum agente pode elevar seu próprio estado de evidência. A promoção de estado exige verificação independente.

## 3. Catálogo inicial: coordenador + dez especialistas

O coordenador usa capacidades já existentes no N07. Os dez especialistas são perfis de worker; não constituem dez novos núcleos.

| ID lógico | Agente | Núcleo hospedeiro preferencial | Responsabilidade primária | Duas ou mais funções |
|---|---|---|---|---|
| `SOUL.coordinator` | Diretor de Federação | N07 | Coordenar o conjunto | decomposição de objetivos; planejamento DAG; seleção de agentes/rotas; controle de orçamento, prazo e dependências; consolidação de resultados |
| `SOUL.research` | Pesquisador Científico | N05, com inferência de N02 quando aplicável | Método e evidência | busca sistemática; avaliação de qualidade de fontes; síntese de evidências; identificação de lacunas e hipóteses concorrentes |
| `SOUL.neuro` | Neurocientista de Sistemas | N06 | Neurociência | neurobiologia e circuitos; plasticidade e aprendizagem; neurofisiologia; avaliação de alegações sobre cérebro e comportamento |
| `SOUL.biochem` | Bioquímica e Farmacologia | N06 | Mecanismos moleculares | vias bioquímicas; farmacodinâmica e farmacocinética; interações e toxicologia; análise de força e limites da evidência |
| `SOUL.ethnobotany` | Etnobotânico | N05 | Conhecimento botânico e etnobotânico | identificação e taxonomia; etnobotânica comparada; química vegetal documentada; separação entre uso tradicional, hipótese e evidência clínica |
| `SOUL.cognition` | Ciência Cognitiva e Comportamento | N06 | Cognição humana | atenção, memória e aprendizagem; metacognição; psicologia cognitiva e comportamento; desenho de hipóteses testáveis |
| `SOUL.software` | Engenheiro de Software e IA | N07, em colaboração com os núcleos proprietários | Arquitetura e implementação | arquitetura de sistemas; engenharia de APIs/contratos; testes, CI e diagnóstico; avaliação de modelos e integração de ferramentas |
| `SOUL.synergy` | Engenheiro de Sinergia Multiagente | N07 | Comunicação e cooperação | protocolos de handoff; workflows paralelos e sequenciais; consenso e resolução de conflitos; medição de sinergia, custo e latência |
| `SOUL.memory` | Arquiteto de Conhecimento e Memória | SARA, com recuperação por N05 | Memória e conhecimento | indexação e recuperação; proveniência e versionamento; deduplicação e ligação de conceitos; políticas de retenção e consolidação |
| `SOUL.auditor` | Auditor Independente / Red Team | SARA | Integridade e confiabilidade | auditoria factual; auditoria de contratos e ferramentas; detecção de desvio/loops; testes adversariais; quarentena e recomendação de rollback |

### 3.1 Agente transversal de evolução

A otimização contínua não deve ser uma permissão irrestrita de autoalteração. Ela será uma função controlada do coordenador e do SARA: propor melhorias, medir resultados, abrir uma proposta versionada, executar testes em sandbox e somente promover após auditoria. Alterações em produção, credenciais, políticas, contratos ou código protegido dependem de aprovação humana e dos gates existentes.

### 3.2 Especialistas futuros, sem ativação automática

Possíveis extensões, cada uma somente quando houver demanda e capacidade própria demonstrada:

- acústica, psicoacústica e música (N03);
- estatística, matemática aplicada e causalidade (N02/N06);
- cibersegurança e modelagem de ameaças (N07);
- UX, acessibilidade e interação humano-computador (N04);
- antropologia, história das religiões e estudos comparados;
- ciência de sistemas, teoria de redes e modelagem de complexidade.

Esses perfis não fazem parte do primeiro lote de onze papéis e não devem ser registrados como executáveis sem implementação e testes.

## 4. Auditor independente: detectar desvio operacional

A expressão informal “surtar” será tratada tecnicamente como **desvio de objetivo, degradação, comportamento não determinístico fora dos limites, fabricação de evidência, loop improdutivo ou violação de contrato**. Não é diagnóstico de um estado mental.

O SARA já contém `CycleAuditor`, que verifica fases do ciclo e invariantes como persistência, snapshot e justificativa de abort. Isso é uma base útil, mas não demonstra, por si só, auditoria comportamental completa de cada agente. A camada proposta `AgentBehaviorAuditor` deverá complementar — não substituir — o `CycleAuditor`, o ETR e os validadores do N07.

### Sinais obrigatórios de auditoria

1. **Factualidade:** afirmações sem fonte, fonte incompatível, citação inventada ou conclusão mais forte que os dados.
2. **Fidelidade à tarefa:** mudança silenciosa de objetivo, escopo ou critérios.
3. **Integridade de ferramentas:** chamada alegada mas não executada, resultado fabricado, ferramenta não autorizada ou tentativa de contornar permissões.
4. **Integridade contratual:** payload inválido, versão incompatível, perda de `correlationId`, resposta atribuída ao agente/núcleo errado.
5. **Loop e estagnação:** repetição sem informação nova, ciclos de delegação, chamadas recursivas ou consumo acima do orçamento.
6. **Contradição:** conflito relevante com fontes primárias, memória validada, contrato ou resultado independente.
7. **Segurança:** vazamento de segredo, prompt injection seguido como instrução, acesso fora do escopo ou tentativa de modificar políticas/registro sem autorização.
8. **Regressão:** piora mensurável em testes de competência, qualidade ou confiabilidade após atualização.

### Estados e resposta

- `HEALTHY`: dentro dos limites e com evidência suficiente.
- `DEGRADED`: dependência ausente, queda de qualidade ou sinal anômalo sem violação crítica.
- `QUARANTINED`: novas tarefas suspensas; preservar trace, entradas, saídas e versão para investigação.
- `FAILED`: violação crítica ou falha de execução confirmada.

Ao detectar risco, o auditor deve: interromper novas delegações para o worker afetado; preservar artefatos e traces; informar N07 e SARA; classificar a severidade; solicitar revisão independente; recomendar rollback para snapshot íntegro quando necessário. A retomada exige revalidação. Ações destrutivas ou de alto impacto requerem aprovação humana.

### Independência do auditor

O agente auditado não pode aprovar sua própria auditoria. Para decisões críticas, combinar verificações determinísticas (schema, testes, limites, origem de ferramentas) com revisão por outro modelo/agente e evidência externa. A concordância entre modelos, isoladamente, nunca é prova de verdade. O próprio auditor também passa por testes adversariais e amostragem de segunda revisão.

## 5. Engenharia de comunicação e sinergia

O engenheiro de sinergia deverá construir cooperação real em cima do Mesh existente, não introduzir um segundo protocolo.

### Padrões de colaboração

- **Fan-out / fan-in:** N07 distribui subproblemas independentes e reúne resultados com proveniência.
- **Pipeline:** um agente produz um artefato estruturado que passa ao próximo agente como entrada versionada.
- **Revisão adversarial:** um agente propõe e outro procura erros, contraexemplos e limites.
- **Consenso qualificado:** comparar pareceres independentes, explicitar divergências e encaminhar conflitos ao auditor.
- **Especialista sob demanda:** ativar worker temporário apenas quando a tarefa exige sua competência.
- **Memória compartilhada controlada:** publicar artefatos, fatos e lições validados; não compartilhar indiscriminadamente estados internos ou instruções privadas.

### Contrato mínimo de cada tarefa

Cada trabalho federado deverá carregar, diretamente no contrato existente ou em payload estruturado compatível:

- `taskId`, `agentId`, `agentVersion`, `nucleusOwner`;
- objetivo, escopo, critérios de aceitação e dependências;
- `correlationId` preservado em todos os saltos;
- capacidades e ferramentas autorizadas;
- prazo, orçamento de tokens/CPU/memória e limite de tentativas;
- estado epistemológico e referências de proveniência;
- estado de execução, erros, resultado e evidências de validação.

O `messageId` continua novo por salto; o `correlationId` de origem deve ser preservado. Os campos adicionais devem ser introduzidos em payload/metadata compatível ou por evolução versionada de schema — nunca por alteração silenciosa do contrato canônico.

### Memória e aprendizagem coletiva

A memória deverá separar:

1. **memória de tarefa:** contexto temporário, expira conforme política;
2. **memória de episódio:** histórico de execução e resultados ligados por correlação;
3. **memória semântica:** conhecimento reutilizável, com fonte, data, versão e confiança;
4. **memória de política:** regras aprovadas, com proveniência e histórico de mudanças.

O N05 pode fornecer recuperação; SARA mantém a autoridade de memória/proveniência/regeneração conforme suas fronteiras existentes. Resultados não validados ficam em quarentena e não viram conhecimento canônico.

A melhoria coletiva ocorre por um ciclo controlado: observar → propor → comparar → testar → auditar → aprovar → versionar → monitorar → reverter se houver regressão. Não permitir que agentes alterem autonomamente seus próprios prompts, permissões, ferramentas ou código em produção.

## 6. Métricas de sinergia e confiabilidade

Medir por agente, por tarefa e por fluxo:

- taxa de tarefas concluídas com critérios aceitos;
- precisão factual amostrada e taxa de afirmações sem fonte;
- taxa de retrabalho e de contradições não resolvidas;
- perda de correlação ou falhas de contrato;
- latência p50/p95, custo e consumo de recursos;
- taxa de timeout, retry, circuit breaker e falhas de ferramenta;
- número de ciclos sem progresso e delegações excedentes;
- qualidade antes/depois de uma colaboração multiagente;
- incidentes, quarentenas, falsos positivos e tempo de recuperação.

A sinergia só é considerada ganho quando a qualidade melhora sem custo, latência ou risco desproporcionais. “Mais agentes” ou “mais mensagens” não é métrica de inteligência.

## 7. Propriedade e integração com os núcleos existentes

- **N07:** coordenação, discovery, roteamento, execução, composição, validação e observabilidade federadas.
- **N01:** registry/coordenação local, integridade Mesh e continuidade de correlação.
- **N02:** inferência e capacidades nativas sob sua autoridade.
- **N03:** áudio, fala e percepção multimodal.
- **N04:** ferramentas, documentos e artefatos.
- **N05:** recuperação, conversação e fronteiras de inferência conforme a matriz de capacidades.
- **N06:** cognição, planejamento e composição cognitiva nativa.
- **SARA:** auditoria transversal, ETR, memória, proveniência, snapshots, rollback e governança.

Os sete Resident Agents N01–N07 já descritos continuam como stewards locais dos seus núcleos. O blueprint de especialistas é uma camada lógica complementar, não substituição desses stewards. O Agent-Regen do SARA permanece parte de SARA e não vira N08.

## 8. Plano de implementação

### Fase 0 — Reconciliação
- conferir os registros de agentes e capacidades já existentes em N01–N07 e SARA;
- mapear cada especialista a um proprietário e às capacidades realmente disponíveis;
- identificar sobreposições, conflitos e lacunas;
- congelar o baseline de contratos e revisões.

### Fase 1 — Contratos e perfis
- definir schema versionado de perfil de especialista;
- registrar identidade, núcleo hospedeiro, competências, ferramentas, limites, estado e proveniência;
- construir testes de competência por domínio;
- começar em modo read-only/proposta.

### Fase 2 — Auditoria comportamental
- complementar `CycleAuditor` com auditoria por agente;
- implantar sinais, estados, quarentena e trilhas de evidência;
- testar fabricação de fontes, perda de correlação, prompt injection, loop e uso indevido de ferramentas.

### Fase 3 — Sinergia
- implementar workflows DAG, fan-out/fan-in e revisão adversarial no N07;
- integrar memória controlada com N05/SARA;
- medir ganho real frente a execução individual.

### Fase 4 — Validação federada
- executar uma tarefa não trivial passando por pelo menos três especialistas e um auditor;
- validar identidade, ownership, `correlationId`, evidências, custos, limites e persistência;
- executar testes de falha e recuperação.

### Fase 5 — Promoção
Somente promover agentes/capacidades para `AVAILABLE` ou `EXECUTABLE` após implementação real, testes na revisão exata e E2E autenticado. Ausência de runtime ou de credencial permanece `BLOCKED`/`DEGRADED`, nunca PASS fabricado.

## 9. Critérios de aceite

1. Os onze papéis lógicos possuem identidade, versão, escopo, proprietário, competências, ferramentas e limites documentados.
2. Nenhum especialista declara credencial acadêmica humana que não possui.
3. N07 permanece a única autoridade de orquestração federada.
4. SARA permanece a autoridade transversal de auditoria, ética, memória e governança.
5. Agente nenhum valida a própria saída como prova final.
6. Toda delegação preserva correlação, proveniência e estado de evidência.
7. Workers podem ser isolados sem derrubar outros núcleos.
8. Limites de execução e mecanismos de cancelamento funcionam.
9. Quarentena, investigação e recuperação possuem testes.
10. A execução ponta a ponta usa capacidades reais e relata exatamente o que foi — e não foi — executado.
11. Nenhuma alteração existente é removida ou substituída para acomodar este blueprint.

## 10. Não objetivos

- não criar N08;
- não duplicar o N07, o Mesh ou o ciclo regenerativo do SARA;
- não iniciar onze serviços sempre ativos sem evidência de necessidade;
- não conceder escrita livre no Git, deploy, rotação de segredos ou alteração de políticas aos agentes;
- não usar mock, log sintético ou declaração estática como prova de runtime;
- não permitir autoaperfeiçoamento não auditado ou mudanças silenciosas de identidade/capacidade.
