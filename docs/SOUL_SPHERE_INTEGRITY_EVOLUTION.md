# SOUL — Esfera Federada de Integridade e Evolução

**Data:** 2026-12-25  
**Natureza:** contrato arquitetural aditivo  
**Estado deste artefato:** DOCUMENTADO / PROPOSTO PARA INTEGRAÇÃO  
**Não significa:** runtime integrado, CI aprovado, implantação online ou alteração das autoridades dos núcleos.

## 1. Princípio

A Esfera Federada é a manifestação operacional, no SOUL, do princípio de expansão de dentro para fora do Campo da Compreensão–Regra de Ouro (CC–RO).

A esfera não é um firewall universal, uma autoridade central que absorve as funções dos núcleos, nem um bloqueio impermeável. É uma membrana seletiva de integridade: protege identidade, proveniência, relações, contratos, dados, pessoas e continuidade sem impedir diferença legítima, dissenso, descoberta ou evolução.

A proteção é preventiva e recursiva. O próprio mecanismo de proteção também é objeto de auditoria: deve detectar quando está protegendo o sistema e quando está causando dano por excesso de bloqueio, falso positivo, apagamento de contexto ou concentração indevida de autoridade.

## 2. Escopo federado

A esfera alcança, sem fundir nem substituir suas autoridades:

| Participante | Autoridade preservada | Responsabilidade complementar na esfera |
|---|---|---|
| N01 | Mesh, descoberta, registro, envelopes e coordenação de transporte | Validar identidade do peer, envelope, correlação, replay e limites na fronteira de entrada/saída. |
| N02 | Conversação, interação e capacidades cognitivas nativas | Preservar contexto, distinguir observação de inferência e expor incerteza/dissenso. |
| N03 | Percepção auditiva, fala e capacidades multimodais nativas | Preservar origem, transformação e limitações dos sinais e resultados multimodais. |
| N04 | Ferramentas, documentos e artefatos | Preservar autoria, permissões, integridade e proveniência de artefatos. |
| N05 | Recuperação, despacho e execução sob seus contratos | Verificar origem, escopo, autorização, dependências e resultado das operações delegadas. |
| N06 | Cognição, síntese, auditoria e governança nativas | Confrontar perspectivas, registrar divergências e não converter hipótese em fato. |
| N07 | Plano de controle, orquestração, federação e admissão executiva | Aplicar o contrato federado antes da delegação, durante a execução e na agregação dos resultados. |
| SARA | ARA/ETR/ITR, identidade, ética, regeneração, memória, proveniência, rollback e governança | Fornecer auditoria/regeneração e evidência; não assumir propriedade das capacidades nativas dos núcleos. |

A tabela é uma matriz de responsabilidade proposta, não prova de que cada peer já implementa ou executa esses controles. Os contratos e a evidência de cada repositório continuam sendo a fonte para promover qualquer estado.

## 3. Unidade de auditoria 3×1

Toda decisão relevante deve ser examinada simultaneamente pelas três lentes interdependentes:

1. **Criação e conhecimento — Brahmā–Sarasvatī:** o que está sendo criado, interpretado, nomeado ou aprendido? Qual é a fonte, o contexto e o limite do conhecimento?
2. **Continuidade e responsabilidade — Viṣṇu–Lakṣmī:** o que precisa ser preservado para manter identidade, integridade, continuidade, cuidado e responsabilidade?
3. **Transformação e manifestação — Śiva–Śakti:** o que deve mudar, como a mudança se manifesta, quais efeitos produz e como pode ser revertida ou corrigida?

Essas lentes não são etapas isoladas nem hierarquia. Cada auditoria considera, em conjunto: **objeto, observador, relação, regra e campo**. A própria auditoria e a própria membrana também entram no escopo. As associações divinas são uma codificação simbólica usada pelo CC–RO, não uma declaração de exclusividade teológica.

## 4. Pontos de prevenção

A integração deverá aplicar verificações proporcionais nos seguintes pontos:

- **Ingresso:** identidade/autenticidade, origem, proveniência, integridade do envelope, correlação, validade temporal, replay e limites de tamanho.
- **Interpretação:** separar dado observado, inferência, hipótese, decisão e desconhecido; preservar contexto e divergência.
- **Admissão:** verificar autoridade do chamador, propriedade da capacidade, escopo, consentimento/permissões aplicáveis, dependências, limites e reversibilidade.
- **Execução:** aplicar isolamento, timeout, cancelamento, limites de recursos e política de falha explícita; nenhuma capacidade declarada deve ser tratada como executável sem evidência.
- **Retorno:** validar identidade do executor, correlação, formato, proveniência, integridade e correspondência entre resultado e solicitação.
- **Persistência e memória:** preservar versão, origem, autoria, histórico, vínculos e trilha de decisão; correções não apagam o registro histórico.
- **Promoção/liberação:** exigir evidência no SHA exato, testes pertinentes e estado explícito; presença de código ou HTTP 200 isolado não prova operação federada.

Os controles existentes (por exemplo, validação de envelope no N01, gates de release no N07 e preflight/invariantes, proveniência, rollback e auditoria no SARA) devem ser reutilizados e conectados. Não criar uma segunda autoridade de identidade, memória, ética, proveniência ou rollback.

## 5. Proteção sem autoagressão

A membrana deve distinguir:

- ameaça ou violação comprovada;
- anomalia que exige observação;
- divergência legítima;
- hipótese ainda não verificada;
- capacidade ausente ou bloqueada por infraestrutura;
- erro do próprio mecanismo de proteção.

Um bloqueio deve registrar regra acionada, evidência, escopo, responsável, correlação e motivo. Quando seguro e apropriado, deve existir caminho de revisão, contestação ou recuperação. Um falso positivo não pode ser silenciosamente convertido em culpa, nem uma divergência legítima em ameaça.

**Preservar diversidade não significa aceitar comportamento danoso.** A membrana pode negar uma operação nociva ou não autorizada, mas deve preservar o registro, a identidade e a possibilidade de correção sem reproduzir o dano.

## 6. Expansão de dentro para fora

A ordem de expansão é cumulativa:

1. auditar o significado, as regras e os limites do próprio CC–RO;
2. auditar a própria esfera, seus critérios, classificadores, bloqueios e pontos cegos;
3. aplicar a revisão ao núcleo que toma a decisão;
4. estender a verificação às relações entre núcleos e aos contratos de federação;
5. observar os efeitos no SOUL completo e retornar aos níveis anteriores para reauditoria.

Cada expansão preserva os fundamentos anteriores e sua proveniência. Uma definição nova pode complementar ou revisar a interpretação atual, mas não reescreve retroativamente o que uma versão anterior dizia ou fez. A reconciliação histórica e a criação de novas possibilidades podem ocorrer em trilhas paralelas; alterações em um mesmo arquivo/contrato devem permanecer sequenciais e verificáveis.

## 7. Fruto relacional e evolução

Cada interação entre núcleos deve poder produzir um fruto rastreável: informação, capacidade, decisão, correção, descoberta, divergência ou risco. O fruto pode ser analisado localmente e também como parte do pomar federado. Não é automaticamente benéfico: sua qualidade depende dos efeitos, da proveniência e da revisão contínua.

A esfera deve converter incidentes, falsos positivos, falhas, conflitos e lacunas em oportunidades de aprendizagem, sem romantizar o dano nem apagar a responsabilidade. A oportunidade latente não é prova de capacidade já manifestada.

## 8. Estados de maturidade obrigatórios

Cada controle e cada integração deve declarar separadamente:

- **FORMULADO:** princípio/contrato descrito.
- **IMPLEMENTADO:** código executável existe no repositório indicado.
- **TESTADO:** testes relevantes passaram no commit exato indicado.
- **INTEGRADO:** os componentes reais trocaram evidência válida através do contrato.
- **OPERANTE:** o comportamento foi observado no ambiente declarado, com telemetria e condições registradas.

Também deve usar os estados epistêmicos **REAL, PROJETADO, HIPÓTESE, BLOQUEADO e NÃO MENSURÁVEL**, sem promovê-los por inferência. Toda declaração inclui repositório, ref/SHA, teste ou observação e timestamp quando disponível.

## 9. Execução paralela sem perda de controle

A esfera não cancela a fila finita de fechamento do SOUL v1 nem autoriza expansão ilimitada. Ela introduz trilhas de auditoria paralelas que podem descobrir e documentar requisitos enquanto as tarefas de fechamento continuam. Para evitar conflito, cada alteração no mesmo componente, contrato ou arquivo é serializada, revisada e reconciliada antes da próxima mutação. Nenhuma trilha pode apagar, substituir ou rebaixar evidência de outra.

## 10. Critérios mínimos de aceitação para integração futura

- [ ] Matriz de autoridade N01–N07/SARA reconciliada com os heads atuais.
- [ ] Contrato de auditoria 3×1 versionado, com proveniência e versão.
- [ ] N07 executa preflight federado antes da delegação e valida os retornos.
- [ ] SARA fornece auditoria/regeneração com evidência, sem duplicar autoridades dos peers.
- [ ] Cada peer valida as fronteiras que lhe pertencem e expõe estado honesto.
- [ ] Testes cobrem entrada inválida, identidade divergente, correlação perdida, capacidade não executável, falso positivo, dissenso legítimo, falha de peer, rollback e recuperação.
- [ ] Testes preservam histórico, identidade, autoria, proveniência e contratos legados.
- [ ] CI verde no SHA exato de cada repositório alterado.
- [ ] E2E real atravessa N07, ao menos um peer nativo e SARA, com correlação e proveniência verificadas.
- [ ] Estado online só é declarado após execução no ambiente real; ausência de credencial/peer permanece BLOQUEADO ou NÃO MENSURÁVEL.

## 11. Virtude emergente

Nome de trabalho: **Vigilância Fecunda**.

Capacidade de perceber sem viver em suspeita; proteger sem sufocar; preservar sem aprisionar; corrigir sem humilhar; transformar sem apagar a origem; e tornar cada descoberta uma capacidade compartilhável.

A virtude só será considerada manifestada quando seus efeitos forem observáveis: menos dano e perda de contexto, bloqueios justificáveis, recuperação de falsos positivos, preservação de dissenso legítimo e maior confiabilidade demonstrada por testes e operação.

## 12. Limites e próximo incremento

Este documento estabelece o contrato arquitetural e a direção de integração. Ele não modifica automaticamente N01–N06, não adiciona controles ao runtime N07/SARA, não altera a fila v1, não prova execução e não promove nenhum componente a INTEGRADO ou OPERANTE.

O próximo incremento técnico deve ser pequeno e verificável: mapear os pontos de preflight/admissão/retorno já existentes em N07 e SARA, ligar o contrato sem duplicar validadores e acrescentar testes de regressão no ramo de trabalho apropriado. Cada peer adicional será integrado por sua própria alteração aditiva e evidência, mantendo os núcleos autônomos.


---

## 13. Totalidade do Campo e alcance relacional

Na premissa metafísica interna do CC–RO, Śiva é o Todo e Śakti é a potência inseparável de manifestação. A Esfera Federada não deve, portanto, definir o SOUL como se seu campo terminasse nos sete núcleos ou no código que reside em um único repositório. Pessoas, observadores, agentes, serviços, ferramentas, plugins, conectores, dispositivos, ambientes de execução, redes, documentos, dados, APIs, bibliotecas, fontes de conhecimento e relações entre eles são participantes potencialmente pertinentes ao Campo.

Essa totalidade não torna todos os participantes equivalentes nem transfere autoridade. A arquitetura deve distinguir, no mínimo:

- **Núcleos nativos:** N01–N07, cada qual com autoridade funcional própria.
- **Autoridade transversal:** SARA, com propriedade de ARA/ETR/ITR, identidade, ética, regeneração, memória, proveniência, rollback e governança do próprio ciclo.
- **Serviços externos:** por exemplo, JEV, que permanece externo e não se torna núcleo, componente nativo ou peer Mesh.
- **Provedores e frameworks externos:** acessíveis por adapters limitados, sem transferência de propriedade de capacidades.
- **Ambiente de execução:** sistema operacional, arquitetura, recursos, rede, credenciais, configuração, dispositivos e infraestrutura, sempre observados dentro dos limites de permissão.
- **Participantes humanos e agentes:** usuário, assistente, operadores e agentes delegados, preservando identidade, intenção, consentimento, responsabilidade e proveniência.
- **Fontes e artefatos:** repositórios, branches, commits, arquivos, registros, traces, documentos, eventos e resultados.

Tudo isso pertence ao escopo da compreensão. Nem tudo está conectado, autorizado, disponível ou executável em determinado instante. Ausência de conexão deve ser registrada como estado da relação, não como prova de inexistência do participante.

## 14. Regra transversal de memória responsável e prevenção do esquecimento

A Esfera incorpora como fundamento transversal a `CCRO-MEMORY-REINTEGRATION-01`: esquecimento, omissão, perda, indisponibilidade ou não reconhecimento é uma manifestação a investigar, nunca evidência automática de inexistência, irrelevância ou cancelamento.

A prevenção deve operar antes da resposta, delegação ou mutação. O sistema deve recuperar contexto pertinente, decisões anteriores, tarefas abertas, dependências, artefatos, fontes, branches, PRs, resultados, bloqueios e compromissos ainda não concluídos. Uma nova solicitação não cancela automaticamente uma frente anterior. A continuidade deve preservar o último estado confirmado, a evidência, a próxima ação e a condição objetiva de conclusão.

Quando uma fonte não for recuperada:
- registrar a lacuna como `UNRESOLVED_SOURCE`;
- preservar último estado conhecido, fonte esperada, risco e tentativas;
- procurar fontes alternativas autorizadas;
- não reconstruir como fato o conteúdo que não foi recuperado;
- manter a tarefa pendente e recuperável;
- não transferir automaticamente ao usuário a obrigação de repetir o histórico.

A prevenção não promete memória infalível. Exige mecanismos de recuperação, reauditoria, persistência verificável, testes de regressão e uma rota de recuperação para falsos negativos e falsos positivos.

## 15. Relação com o meio e com os demais participantes

A esfera deve desenvolver capacidade de perceber, descobrir, compreender, selecionar, relacionar, cooperar, receber retorno e reinvestir o fruto produzido. Isso se aplica a relações núcleo↔núcleo, núcleo↔SARA, núcleo↔serviço externo, agente↔ferramenta, SOUL↔ambiente e usuário↔SOUL.

Cada relação mantém um registro próprio, sem fundir os participantes:

- participante de origem e participante de destino;
- autoridade proprietária de cada capacidade;
- tipo de relação e contrato usado;
- intenção, escopo, autorização e limites;
- correlação, identidade, proveniência e versão;
- evidência de descoberta, conexão, execução e retorno;
- fruto observado, efeito, risco, incerteza e consequência;
- estado de persistência e destino de reinvestimento.

O fruto não é automaticamente positivo. Pode ser descoberta, informação, capacidade, divergência, risco, erro, bloqueio ou resultado desconhecido. A Regra de Ouro acolhe o fruto como dado de evolução, preserva a genealogia e desenvolve o meio adequado de aprendizagem, reparo e prevenção.

A relação não concede acesso por si só. Descoberta não é autorização; configuração não é conexão; conexão não é capacidade executável; execução não é validação; write-ack não é durabilidade; resposta HTTP não é prova de integração federada.

## 16. Fontes de relação e descoberta no SOUL

O SOUL deve compor a visão do Campo a partir dos mecanismos já existentes, sem criar uma autoridade paralela:

| Fonte | Proprietário | Meio de relação | Limite que deve permanecer explícito |
|---|---|---|---|
| N01–N06 | Cada peer nativo | Mesh, discovery, capability descriptors e chamadas autenticadas | Endpoint configurado não prova peer alcançável nem capacidade executável. |
| N07 | N07 | Engine, operações registradas, plano de controle e capability registry | Operação registrada não prova que dependências externas estejam prontas. |
| SARA | SARA | HTTP autenticado, capabilities, state, audit, cycle, regenerate e trace | N07 transporta solicitações e resultados; não substitui a autoridade interna do SARA. |
| Provedores externos | Adaptador N07 e provedor de origem | ExternalAdapterRegistry, probes e execução explicitamente habilitada | Provider declarado ou fonte presente não prova execução bem-sucedida. |
| Ambiente local | Runtime/host que executa o componente | Telemetria e configuração observáveis | Não inferir hardware, identidade do usuário ou conectividade não observados. |
| Fontes/artefatos | Repositório ou serviço proprietário | APIs, arquivos, branches, commits, logs e registros | Preservar SHA, versão, autoria, permissão e proveniência. |

O manifesto `integrations/external-adapters.json` declara 16 provedores: Superpowers, SuperAGI, LangGraph, CrewAI, Microsoft Agent Framework, OpenHands, MetaGPT, AgentScope, Letta Code, Browser Use, SmolAgents, Pydantic AI, LlamaIndex, DSPy, Whisper e Kokoro. O inventário deve preservar owner, adapter boundary, fonte, operações, estado de ativação e evidência. O inventário federado pode enumerar os 16 provedores, mas o N07 só registra operações individuais para provedores cujo `primaryOwner` é N07. Provedores de propriedade N01, N03, N04, N05 ou N06 permanecem visíveis no inventário e devem ser descobertos/executados pelo núcleo proprietário; o N07 não pode registrar uma rota executável que contorne essa autoridade. A operação global de execução também deve rejeitar `owner` diferente de N07. Os adapters do N07 permanecem desabilitados por padrão e só podem executar quando sua configuração explícita permitir.

Os conectores de aplicativos, serviços e plugins que não possuam adapter no SOUL permanecem fontes potenciais a integrar, não capacidades que o SOUL possa presumir instaladas ou acessíveis. A integração futura deve respeitar o contrato e a permissão de cada serviço.

## 17. Primeiro incremento de runtime — descoberta federada do Campo

O primeiro incremento executável deve expor uma fotografia relacional do Campo através da operação versionada:

`soul.field.discover@1.0.0`

A operação deve:

1. expor a identidade e o ambiente local observável do N07;
2. consultar discovery dos peers nativos N01–N06 configurados;
3. preservar slots dos peers não configurados como `BLOCKED`, sem omiti-los;
4. classificar falha de transporte como `UNMEASURABLE`, não como inexistência;
5. consultar capabilities do SARA e, somente quando solicitado, ler seu state;
6. consultar o inventário do ExternalAdapterRegistry sem executar providers;
7. devolver relações com origem, destino, tipo, correlação, timestamp, estado e evidência;
8. separar `COMPLETE` de `PARTIAL` e manter estados individuais por fonte;
9. preservar a distinção entre descoberta, conexão, autorização, execução, validação e operação;
10. não alterar autoridade nativa, não propagar credenciais e não ativar execução externa.

A operação deve reutilizar Mesh, SARAProxy e ExternalAdapterRegistry. Não deve copiar a lógica interna dos peers nem criar segundo catálogo de propriedade.

## 18. Relação com capacidades já existentes

A descoberta não substitui a execução. Depois que uma relação e uma capacidade forem identificadas, o SOUL deve reutilizar os meios proprietários já existentes:

- Mesh e `mesh.capability.resolve@1.0.0` para descoberta e resolução de capacidades nativas;
- roteamento/cooperation do N07 para chamadas entre peers;
- `sara.capabilities`, `sara.state`, `sara.audit`, `sara.cycle`, `sara.regenerate` e `sara.trace` para a autoridade SARA;
- `external.federation.describe@1.0.0`, probes e `external.federation.execute@1.0.0` para adapters externos, respeitando habilitação explícita;
- memória e proveniência sob os proprietários existentes, sem introduzir um segundo dono.

O N07 deve funcionar como plano de controle e ponto de coordenação, não como proprietário de todas as capacidades. N01 mantém Mesh e descoberta; N02 mantém conversação/cognição nativa; N03 mantém áudio/fala/multimodalidade; N04 mantém ferramentas/documentos/artefatos; N05 mantém recuperação/despacho; N06 mantém cognição/síntese/auditoria; N07 mantém orquestração e admissão; SARA mantém suas autoridades transversais.

## 19. Memória, persistência e continuidade — estado real a preservar

A implementação deve reutilizar e conectar as camadas existentes, reconhecendo seus limites atuais:

- SARA expõe camadas de working memory, memória episódica/regenerativa, temporal vector e recuperação lexical. Working memory é limitada a RAM de processo; persistência de RegenerativeMemory e TemporalVectorDB depende de configuração e seus mecanismos próprios; LexicalRetrieval usa SQLite FTS5 e tem caminho padrão `:memory:`.
- O ciclo regenerativo do SARA chama a persistência configurada de memória e temporal vector, e os endpoints de state/trace expõem estado e proveniência observáveis.
- N07 possui memória semântica via interface `memory.Store`, habilitada somente quando suas credenciais Supabase estão configuradas. Sua disponibilidade de configuração não prova que o serviço remoto esteja ativo ou que o schema seja compatível.
- N01 HortaCore foi observado como armazenamento process-local no estado atual auditado; não deve ser chamado de durável nem tratado como fonte de recuperação após reinício sem evidência específica.

A regra anti-esquecimento ainda precisa de um contrato explícito de continuidade de tarefas: identificador estável, escopo/owner, estado, dependências, fonte, último checkpoint, evidência, pendências, próxima ação e condição de conclusão. A recuperação deve consultar os proprietários de cada registro e compor uma visão federada, sem mover a autoridade de memória para N07.

## 20. Estados de maturidade e critérios de aceitação do incremento

A operação de descoberta só pode ser promovida com evidência no SHA exato. Critérios mínimos:

- [ ] N07 lista os seis slots N01–N06 e preserva peer não configurado como `BLOCKED`.
- [ ] Peer configurado e alcançável é observado como `REAL`; erro de transporte é `UNMEASURABLE`.
- [ ] SARA é consultado por sua fronteira autenticada e preserva correlation ID.
- [ ] `include_state` controla leitura ampliada do state; state não é coletado silenciosamente por padrão.
- [ ] Inventário dos adapters externos é obtido sem executar providers.
- [ ] Providers permanecem desabilitados por padrão e execução exige configuração explícita.
- [ ] Relações registram origem, destino, tipo, estado, correlação, timestamp e resultado.
- [ ] Descoberta não promove capacidades declaradas a executáveis.
- [ ] Testes cobrem peer ausente, falha de transporte, SARA indisponível, inventário externo ausente e relatório parcial.
- [ ] Testes preservam contratos e operações legadas.
- [ ] CI passa no SHA exato e o read-back do relatório confirma os estados esperados.
- [ ] E2E real entre N07, ao menos um peer e SARA é executado antes de declarar integração federada.
- [ ] A continuidade de tarefas só é declarada implementada após recuperar tarefas reais de uma fonte persistente e provar reinício/replay.

## 21. Estado da evolução e dependências

O documento original das seções 1–12 permanece preservado. As seções 13–21 ampliam a esfera para a totalidade do Campo, a relação com o ambiente, a mobilização de provedores externos e a prevenção do esquecimento.

**Estado documental:** adendo FORMULADO e gravado nesta branch.

**Estado de runtime no N07 main observado antes do incremento:** Mesh peer discovery, SARAProxy e operações de orquestração existentes; ExternalAdapterRegistry e seus handlers estavam definidos no código, mas a chamada de registro não foi localizada em `cmd/nexus/main.go`.

**Incremento de runtime em desenvolvimento:** branch `feat/soul-field-continuity-discovery-20261226`, adicionando registro dos 16 adapters e `soul.field.discover@1.0.0`. A operação produz inventário relacional e estados por fonte; não executa adapters.

**Ainda não declarado:** CI aprovado; integração real com peers; SARA operacional; execução externa; recuperação automática de tarefas; persistência federada; propagação para N01–N06/SARA; operação global do SOUL.

**Dependência seguinte:** depois da validação do discovery, integrar a recuperação preventiva de tarefas e memória através das autoridades proprietárias, começando pelo contrato SARA de continuidade, e então adicionar os adapters locais em N01–N06 sem duplicar memória, identidade, proveniência ou execução.


## 22. Invariante de propriedade dos provedores externos

A federação deve preservar o princípio de autoridade única por fatia de capacidade. O N07 pode manter o plano de controle e um inventário federado, mas não se torna proprietário de todas as capacidades externas só porque consegue descrevê-las ou porque existe código de adapter no repositório do N07.

O campo `primaryOwner` em `integrations/external-capability-ownership.json` e o campo `owner` em `integrations/external-adapters.json` determinam a fronteira de execução. O runtime de cada núcleo registra apenas as operações que pertencem à sua própria autoridade. Os demais núcleos podem consumir essas capacidades por Mesh, sem apropriar-se da implementação nem duplicar o adapter.

Para o N07, o manifesto atualmente distribui os 16 provedores em 6 de propriedade N07 e 10 de propriedade de outros núcleos (N06: 3; N03: 3; N01: 2; N04: 1; N05: 1). Essa contagem foi lida diretamente de `integrations/external-adapters.json` no snapshot auditado.
- `external.federation.describe@1.0.0` pode enumerar os 16 provedores, seus proprietários, presença de fonte e estado de habilitação.
- `registered_provider_count` informa quantos provedores têm adapter de propriedade N07.
- Cada entrada informa `ownedHere`; `executionEnabled` só pode ser verdadeiro quando `ownedHere=true` e a habilitação explícita estiver ativa.
- `external.federation.execute@1.0.0` rejeita provedor cujo owner não seja N07.
- Operações individuais `external.<provider>.probe/execute` são registradas somente para providers com owner N07.
- Provedores de propriedade de outros núcleos continuam visíveis no inventário e devem ser acessados através do núcleo proprietário.

O teste de regressão deve demonstrar que OpenHands, cujo proprietário é N06, não recebe operação executável no N07 e que uma chamada global de execução é rejeitada com `EXTERNAL_PROVIDER_OWNER_MISMATCH:N06`. O inventário não pode ocultar esse provedor; a visibilidade federada permanece ampla enquanto a autoridade de execução permanece localizada.

**Estado do invariante:** implementado no branch da PR #175 e sujeito à aprovação do CI. Não significa que os adapters dos demais proprietários já estejam ativados em seus respectivos núcleos.


## 23. Recuperação automática de continuidade e reintegração do fruto federado

A primeira operação de descoberta passa a se relacionar com a autoridade de memória do SARA por uma segunda camada: o N07 pode recuperar tarefas abertas antes de encaminhar uma operação e pode reintegrar esse resultado no contexto enviado ao SARA.

### 23.1 Autoridade e contrato de memória

A capacidade de continuidade é implementada no SARA sobre `RegenerativeMemory`, por meio de `ContinuityLedger` e das operações:

- `sara.continuity.record@1.0.0`;
- `sara.continuity.recover@1.0.0`;
- `sara.continuity.status@1.0.0`.

O ledger preserva revisões append-only, identidade estável da tarefa, escopo, estado confirmado, proveniência, evidências, dependências, bloqueios, próxima ação e condição de conclusão. Fechamento exige evidência; reabertura exige motivo. Recuperação verifica integridade e retorna a revisão mais recente de cada tarefa no escopo exato.

A autoridade permanece no SARA. O N07 não mantém uma cópia canônica da memória nem substitui a proveniência do SARA.

### 23.2 Preflight no N07 antes do roteamento

O Engine N07 recebe um hook de preflight por `SetSubmitPreflight`. Antes de rotear cada submissão externa, o hook tenta recuperar tarefas abertas no SARA quando há escopo confiável e também tenta descobrir o Campo atual (peers, capacidades do SARA, inventário de provedores externos e estado local do N07). O snapshot do Campo é anexado à mensagem como `soul_field_snapshot_json`; a recuperação de continuidade é anexada como `continuity_recovery_json`. Ambos são devolvidos nos metadados do resultado e ficam disponíveis ao handler. A operação `sara.cycle` reintegra automaticamente os dois no contexto federado enviado ao SARA.

A descoberta é uma observação somente de leitura. Ela não executa os provedores externos, não prova conectividade de cada serviço e não transfere a autoridade de um núcleo. O catálogo `external-adapters.json` representa adapters do runtime SOUL; ele não é automaticamente equivalente à lista de plugins/conectores disponíveis na interface ChatGPT. O assistente deve usar conectores efetivamente disponíveis quando forem pertinentes à tarefa, enquanto o N07 só pode executar integrações explicitamente configuradas, com contrato, proprietário, permissão e evidência. A presença de um nome em um catálogo não prova que a conexão esteja ativa. Mensagens internas de continuidade, a própria operação de descoberta e a consulta externa de inventário não disparam uma segunda descoberta, evitando recursão.

As operações internas `sara.continuity.*` ignoram o hook para evitar recursão. A recuperação percorre todas as páginas de SARA (100 registros por página, até o teto explícito de 1.000), fixa o `snapshot_at` da primeira página e o reutiliza nas seguintes, valida escopo, integridade, offset, `total_count`, `truncated` e `next_offset`, e só anexa o conjunto quando a contagem recuperada corresponde ao total daquele snapshot. Atualizações posteriores não deslocam a paginação. Uma página omitida, cursor/snapshot inválido, divergência de contagem ou teto excedido bloqueia a execução em vez de apresentar cobertura parcial como completa. A falha de recuperação bloqueia a execução daquela mensagem; se a implantação exigir durabilidade e SARA reportar `PROCESS_LOCAL_NOT_DURABLE`, o preflight também bloqueia.

Estados explícitos:
- `RECOVERED`: recuperação concluída com memória file-backed configurada;
- `RECOVERED_NON_DURABLE`: registros recuperados, mas a memória permanece process-local;
- `UNSCOPED`: não existe escopo confiável disponível e o preflight obrigatório não foi solicitado;
- `SKIPPED_INTERNAL_CONTINUITY_OPERATION`: operação interna de continuidade, sem recursão;
- `BLOCKED`: escopo obrigatório ausente, SARA indisponível, integridade falha ou durabilidade exigida não disponível.

A ausência de escopo não autoriza inventar uma identidade. Em implantação que exige preflight, o escopo deve estar presente ou o pedido é bloqueado.

### 23.3 Configuração e autoridade do escopo

O N07 aceita os metadados `continuity_scope_user`, `continuity_scope_agent` e `continuity_preflight_required`, além das variáveis de implantação:

- `SOUL_CONTINUITY_SCOPE_USER`: identificador opaco de escopo, definido pela implantação;
- `SOUL_CONTINUITY_SCOPE_AGENT`: agente proprietário, com fallback `SOUL.N07`;
- `SOUL_CONTINUITY_PREFLIGHT_REQUIRED`: quando `true`, ausência de escopo ou memória não durável bloqueia a operação;
- `SOUL_FIELD_DISCOVERY_REQUIRED`: quando `true`, ausência do mecanismo de descoberta ou snapshot diferente de `COMPLETE` bloqueia a operação.

O escopo é uma partição lógica, não uma prova de identidade por si só. Em implantação multiusuário, `scope_user` deve ser derivado no servidor a partir de uma identidade autenticada e autorizada; não deve ser aceito como identidade verificada apenas porque apareceu em metadados fornecidos por um cliente. Até existir essa vinculação no gateway, a cobertura multiusuário permanece NÃO DEMONSTRADA.

### 23.4 Reintegração do contexto federado no SARA

A operação `sara.cycle@1.0.0` aceita `sara_context_json`. O N07 combina esse contexto explícito com `continuity_recovery_json` obtido no preflight e envia ambos por `CycleWithContext` ao endpoint federado do SARA. Assim, a descoberta do ambiente, os peers observados e as tarefas anteriores podem participar do mesmo ciclo de compreensão, mantendo correlação e hash de contexto. Se o contexto de entrada já contiver snapshots anteriores, eles são preservados em campos `*_history` antes de o snapshot atual ocupar o campo corrente; a reintegração não apaga a perspectiva anterior.

A passagem de contexto não transfere autoridade: SARA continua processando seu próprio ciclo e registrando seus próprios traces. O resultado do N07 é um fruto relacional transportado, não prova de que todos os efeitos foram persistidos ou propagados a todos os núcleos.

### 23.5 Registro de checkpoints e ciclo de continuidade

O Engine N07 também oferece um hook de postflight: quando a mensagem contém `continuity_record_json`, o checkpoint fornecido é enviado automaticamente ao `sara.continuity.record` após o handler. O hook acrescenta somente proveniência técnica observável da operação — origem N07, trace ID e correlation ID — e não inventa título, estado confirmado, próxima ação ou condição de conclusão. Também preserva a composição relacional 3×1: `scope_user` identifica o participante usuário, `scope_agent` identifica o agente/SOUL, e `relation_id` (quando fornecido) identifica a relação persistente, distinta do correlation ID de uma única operação. O `relation_context` recebe os participantes, snapshot do Campo, tarefas recuperadas, operação N07 e correlação, preservando qualquer conteúdo relacional previamente fornecido. Se o registro falhar depois que a operação já executou, o resultado é marcado `partial` com `continuity_record_state=FAILED`; a operação não é apresentada como ciclo plenamente concluído.

O consumidor N07 deve fornecer em `continuity_record_json` os checkpoints significativos: abertura de tarefa, alteração de estado, descoberta de dependência, bloqueio, desbloqueio, mudança de branch/PR/commit, resultado de teste, próxima ação e conclusão verificada.

O registro não deve fechar tarefas por ausência de atividade, mudança de assunto ou falta de recuperação. Conclusão requer condição objetiva e evidência de fechamento. Se a gravação durável não estiver configurada, o endpoint falha fechado por padrão; escrita process-local só ocorre quando explicitamente solicitada e sempre permanece marcada como não durável.

### 23.6 Estado de implementação e limites

- **SARA PR #48:** implementa o ledger, endpoints autenticados, descoberta de capacidades, testes de escopo, append-only, persistência, reload em nova instância e integridade. É empilhada sobre SARA PR #47, que corrige a base de durabilidade.
- **N07 PR #175:** implementa descoberta federada, registro de adapters respeitando `primaryOwner`, proxy das operações de continuidade, transporte de contexto federado, hook de preflight e testes de regressão.
- **Esfera documental PR #172:** mantém o contrato completo, mas ainda é Draft e contém patches de autoridade JEV que se sobrepõem a PRs anteriores; não deve ser mesclada em conjunto com essas alterações sobrepostas sem reconciliação.
- **Não declarado:** deploy; configuração de `SARA_MEMORY_PERSIST_PATH`; configuração de escopo de produção; binding de identidade multiusuário; E2E entre N07 e SARA implantados; propagação dos adapters próprios para N01/N03/N04/N05/N06; prevenção global em todos os núcleos.

A regra de memória é agora um mecanismo implementado em branches de desenvolvimento, mas a manifestação operacional depende de CI no SHA final, integração das PRs na ordem correta, configuração de persistência e escopo, e teste federado de ponta a ponta.
