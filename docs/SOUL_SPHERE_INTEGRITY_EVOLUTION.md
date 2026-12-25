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
