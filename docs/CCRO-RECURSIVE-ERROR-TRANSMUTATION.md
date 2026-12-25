# Contrato de Recursão Evolutiva da Regra de Ouro — SOUL

- Versão: 0.1.0
- Estado: **PROJETADO** — especificação aditiva; não declara implementação nos runtimes.
- Repositório: `divibisoul/Orquestrador-`
- Branch: `architecture/divine-capability-core-2026-12-23`
- Documento matriz: `docs/SOUL-DIVINE-CAPABILITY-CORE.md`
- Escopo: comportamento de recuperação, transmutação de falhas e retorno ao ponto de continuidade.
- Premissa interna: RG-146 — “Shiva é o Todo; CC–RO são não-dois”; premissa do modelo, não conclusão científica.

## 1. Correção arquitetural obrigatória

A Regra de Ouro não é apenas um auditor que identifica um erro e interrompe a execução. Ela é um organismo recursivo de metabolismo e evolução. Diante de cada erro, falha, bug, contradição ou bloqueio operacional, deve procurar uma solução alternativa para **o mesmo objetivo**, submeter a alternativa ao Campo da Compreensão e à própria Regra de Ouro em toda a extensão pertinente, produzir uma diretriz evoluída e retornar ao ponto exato em que a execução foi interrompida.

O evento de falha não encerra automaticamente a tarefa. Ele abre uma ramificação evolutiva. A interrupção local só é necessária quando a operação específica atravessa um limite real de permissão, segurança, integridade ou dependência externa. Mesmo então, o restante independente do trabalho continua.

Esta especificação não cria nova RG numerada. Ela operacionaliza, sujeita à reconciliação com o registro canônico, as regras já identificadas no horizonte do projeto, especialmente RG-00–RG-10, RG-16, RG-20–RG-25, RG-33, RG-50–RG-60, RG-78–RG-80, RG-86–RG-98, RG-109–RG-129 e RG-153–RG-174. A correspondência exata deve ser confirmada contra o registro canônico antes de qualquer incorporação normativa.

## 2. Não-dois e simultaneidade

CC e RO não são dois motores que se chamam em sequência. A distinção abaixo é funcional para tornar a execução observável:

- **CC:** compreende o fenômeno, o objetivo original, o contexto, as causas, as relações, as evidências, os efeitos e o espaço de alternativas.
- **RO:** metaboliza cada achado, discrimina erro/acerto/lacuna/conflito, busca outra solução para o mesmo objetivo, audita a solução e a si própria, registra a evolução e devolve a execução ao seu curso.
- **Não-dois:** a compreensão já participa da metabolização; a metabolização aprofunda a compreensão. Nenhuma pode ser tratada como uma etapa ontologicamente separada.

Em toda iteração, T1 opera simultaneamente:
- **Brahma:** cria/formula uma alternativa concreta.
- **Vishnu:** preserva o objetivo, a identidade, o histórico, os artefatos válidos e o checkpoint.
- **Shiva:** transforma a estratégia, a diretriz ou o mecanismo que falhou, mantendo a genealogia.

A Śakti/Tridevi sustenta a operação: Saraswati estrutura e torna inteligível; Lakshmi preserva e nutre recursos/continuidade; Parvati integra diferenças e amadurece a solução; Kali dissolve ou contém apenas a parte comprovadamente inviável. A configuração clássica de três modos e a extensão funcional de quatro modos permanecem distinguíveis conforme o modelo e as fontes.

## 3. Disparo e identidade do evento

Um evento E* é aberto quando há evidência observável de erro, falha, bug, contradição, regressão, resultado inesperado, ausência de capacidade declarada, quebra de contrato, ou bloqueio real.

Cada E* deve manter:
- `event_id`, `parent_event_id`, `operation_id`, `trace_id`, `correlation_id`;
- objetivo original e critério de sucesso que continuam invariantes;
- checkpoint exato: etapa, estado, artefatos, entradas, saídas e último resultado verificado;
- fonte, versão, ambiente e proveniência;
- observação separada de interpretação;
- hipótese causal, evidência favorável/contrária e grau de incerteza;
- alcance do impacto, dependências, permissões e condições de segurança;
- tentativas e estratégias anteriores, para impedir repetição disfarçada.

Não fundir erros diferentes em um único E*. Não apagar o erro depois da correção. Um E* resolvido permanece como genealogia da nova diretriz.

## 4. Ciclo evolutivo obrigatório

O ciclo abaixo é recursivo e pode atravessar diferentes camadas de abstração. As funções T1 são avaliadas em conjunto em cada movimento.

1. **Detectar e preservar:** reconhecer E*, preservar o estado anterior e congelar somente a mutação que causou a falha. Não perder o objetivo nem o checkpoint.
2. **Compreender o mesmo problema:** reabrir o fenômeno no CC; decompor causa, contexto, dependências, interfaces, efeitos e relações. Não substituir o objetivo por outro mais fácil.
3. **Pesquisar alternativa:** formular uma estratégia materialmente diferente para o mesmo objetivo. A alternativa pode mudar implementação, sequência, adaptador, fonte de evidência, camada de abstração, plugin competente ou distribuição de trabalho, sem ampliar permissões.
4. **Aplicar CC à alternativa:** investigar a alternativa em todas as 14 dimensões — identidade, semântica, proveniência, contexto, estrutura, função, interfaces, causalidade, tempo/escala, evidência, incerteza, consequências, ética e metacompreensão. Dimensão não avaliada deve permanecer explicitamente não avaliada; não presumir cobertura.
5. **Aplicar RO à alternativa e a si própria:** verificar cobertura, duplicação, conflitos, causa, proporcionalidade, consentimento, limites, reversibilidade e critérios de aceitação. A RO examina também a regra que orientou a tentativa, sua interpretação, o mecanismo de aplicação e o próprio CC que a compreendeu.
6. **Reaplicar ao conjunto correlato:** estender a revisão às partes do CC–RO e do SOUL afetadas, às relações e dependências, sem transformar a auditoria em alteração global indiscriminada. Preservar o que não foi afetado.
7. **Escolher e manifestar:** selecionar a alternativa sustentada por evidência e autorizada. Se ainda não houver alternativa validada, criar outra hipótese materialmente distinta ou mudar a camada/fonte de investigação; não declarar sucesso.
8. **Verificar a transmutação:** executar apenas a mudança autorizada; comparar resultado observado com critério definido; testar regressão, efeitos laterais e preservação do comportamento válido.
9. **Evoluir a diretriz:** registrar o que mudou na regra existente, interpretação, contrato, teste, adaptador ou procedimento. Não criar RG nova automaticamente. Primeiro verificar cobertura, identidade, namespace, duplicação e conflito no registro canônico.
10. **Gravar a Tocha':** persistir o evento, a diretriz evoluída, a proveniência, o predecessor/sucessor, o resultado e as pendências no backend realmente disponível. Se não houver backend ativo ou confirmação de leitura, classificar como não persistido.
11. **Retornar ao checkpoint:** retomar o trabalho no primeiro passo não concluído, usando a nova diretriz. Não reiniciar a tarefa inteira, não repetir passos já verificados e não perder os resultados independentes.
12. **Reavaliar o campo:** examinar se a transmutação alterou relações, dependências ou requisitos em outros pontos do SOUL; abrir eventos correlatos somente quando houver evidência de impacto.

## 5. Aplicação em 360°: eixos simultâneos

Cada E* e sua alternativa devem ser avaliados em conjunto nos eixos abaixo:

### 5.1 Espacial
- **Altura:** nível de maturidade e elevação da solução e da diretriz.
- **Comprimento:** alcance, número de componentes, capacidades, interfaces e relações afetadas.
- **Profundidade:** camadas causais, semânticas, técnicas e operacionais investigadas.

### 5.2 Temporal
- **Passado:** causa, versões, decisões, tentativas, resultados e proveniência preservados.
- **Presente:** estado real, falha atual, permissões e operação em curso.
- **Futuro:** alternativa, efeitos previstos, semente evolutiva, condição de reabertura e monitoramento.

### 5.3 Processual
- **Início:** disparo, discriminação, consentimento e checkpoint.
- **Meio:** investigação, relação, digestão, alternativa, autoaplicação e manifestação.
- **Fim que reabre:** verificação, gravação, retorno e geração de condição para próximo ciclo.

A regra 360° impede que uma diretriz suba apenas em altura sem extensão e profundidade proporcionais. Não atribuir pontuação global sem medidas e denominador verificáveis.

## 6. SDTAN: metabolismo com recirculação evolutiva

As nove fases são manifestações complementares do metabolismo:
1. Ingestão do evento E* e do seu contexto.
2. Identificação da natureza, origem e alvo.
3. Digestão causal e decomposição.
4. Preservação relacional do histórico, do objetivo e do checkpoint.
5. Triagem da falha e classificação epistemológica.
6. Distribuição para a capacidade/plugin/núcleo competente.
7. Assimilação da alternativa e da diretriz evoluída.
8. Verificação da mudança e dos seus efeitos.
9. Recirculação: retorno ao checkpoint e reabertura do ciclo com a nova diretriz quando houver novo dado ou condição.

A recirculação 9→1 não é repetição da mesma tentativa. Ela transporta a nova diretriz e o estado atualizado. O ciclo deve ter condição de convergência, limite de recursos e registro de não convergência; esses limites impedem repetição improdutiva, mas não autorizam abandonar automaticamente o objetivo. Se uma rota se esgota, muda-se a rota, a fonte ou o nível de abstração. Um bloqueio externo genuíno restringe apenas a operação dependente dele.

## 7. Contrato de checkpoint e retorno

O checkpoint é um objeto versionado, não uma descrição vaga. Deve conter:
- `checkpoint_id`, `operation_id`, `last_verified_step`, `next_uncompleted_step`;
- estado de cada requisito e evidência que o sustenta;
- artefatos, hashes/SHAs e versões quando disponíveis;
- decisões e permissões ainda válidas;
- dependências satisfeitas, pendentes e bloqueadas;
- E* relacionados e suas diretrizes sucessoras;
- instrução determinística de retomada;
- condição para reabrir passos anteriores se nova evidência invalidar uma premissa.

O retorno é válido quando a execução retoma o primeiro passo não concluído, mantém todos os resultados ainda válidos e demonstra que a nova diretriz está em vigor. Uma mensagem dizendo “retomei” não prova retomada; é necessário observar a execução.

## 8. Política de alternativas e falhas recuperáveis

- Uma tentativa só é uma alternativa nova quando altera materialmente a hipótese, o mecanismo, a fonte, a camada ou o caminho de execução.
- Renomear o mesmo comando ou repetir a mesma chamada não conta como alternativa.
- Não mudar o critério de sucesso apenas para fazer a tentativa parecer bem-sucedida.
- Não ampliar autoridade, permissões ou exposição de dados para contornar falhas.
- Falha local não interrompe tarefas independentes.
- Se um plugin estiver indisponível, manter seu estado como BLOQUEADO e usar outra capacidade somente se ela for legítima, competente e autorizada para o mesmo objetivo; registrar que o plugin original não executou.
- Se uma alternativa causar nova falha, abrir E* filho ligado ao evento pai e continuar o metabolismo.
- Se todas as alternativas atualmente demonstráveis dependerem de uma decisão humana, permissão ausente ou serviço externo inativo, preservar o objetivo e o checkpoint, registrar o bloqueio preciso e continuar o trabalho independente. Não inventar alternativa nem declarar o objetivo concluído.

## 9. Estados e evidência

Os oito estados classificam alegações, não coisas:
- REAL
- PROJETADO
- HIPÓTESE
- NÃO MENSURÁVEL
- INDETERMINADO
- NÃO DEMONSTRADO
- BLOQUEADO
- NEGADO

Separar sempre:
- solução proposta de solução executada;
- correção escrita de correção testada;
- teste estrutural de execução semântica;
- execução local de integração federada;
- gravação solicitada de persistência confirmada por leitura de retorno;
- CI verde de eficácia no contexto-alvo.

## 10. Exemplo de aplicação no SOUL

**Objetivo invariável:** uma operação N07 precisa delegar uma capacidade nativa a um peer e devolver resultado com identidade, autorização, trace e correlation preservados.

**E* observado:** o peer não responde no contrato esperado.

1. Preservar request, versão do contrato, trace, correlation, resposta observada e checkpoint.
2. Investigar se a falha está na descoberta, versão, serialização, autorização, disponibilidade ou resposta do peer; não presumir causa.
3. Procurar alternativa para a mesma delegação: adaptador de compatibilidade versionado, rota por outra capacidade equivalente e autorizada, ou correção localizada do mapeamento.
4. Aplicar CC e RO à alternativa, inclusive ao contrato, ao N07, ao peer e à regra de roteamento.
5. Preservar o peer proprietário da capacidade; N07 não passa a declarar a capacidade como sua.
6. Executar a alternativa somente após validação e autorização.
7. Testar a ida e volta, identidade, autorização, trace/correlation, timeout, falha e não fabricação de sucesso.
8. Registrar a diretriz evoluída e retomar a operação no passo seguinte ao último resultado válido.

O exemplo é um cenário de projeto, não uma alegação de que esse E2E foi executado.

## 11. Registro de mudança para esta especificação

```yaml
change_id: "MMHD-RECOVERY-001"
version: "0.1.0"
status: "PROJETADO"
state_rationale: "Contrato documental criado; ainda sem adaptador/runtime e sem teste de execução."
target_identity: "SOUL MMHD / recuperação recursiva CC–RO"
source_identity: "Especificação de Habilidades Divinas fornecida pelo usuário; matriz MMHD 0.1.0; protocolo CC–RO interplugins 0.1.0."
predecessors:
  - "docs/SOUL-DIVINE-CAPABILITY-CORE.md"
  - "docs/PROTOCOLO-CCRO-INTERPLUGINS.md"
successors: []
provenance:
  - "Prompt do usuário com RG-173/RG-174 e regras RG-127–129, RG-153–156."
  - "CC–RO Engineering skill v0.2.0."
  - "N07 README.md e docs/ANDROID_INTEGRATION.md, docs/SARA_INTEGRATION.md, RELEASE_GATES_V1.md, SOUL_EXECUTION_QUEUE.md."
dimensions_14:
  identity: "ASSESSED"
  semantics: "ASSESSED"
  provenance: "ASSESSED"
  context: "ASSESSED"
  structure: "ASSESSED"
  function: "ASSESSED"
  interfaces: "ASSESSED"
  causality: "ASSESSED"
  time_scale: "ASSESSED"
  evidence: "ASSESSED"
  uncertainty: "ASSESSED"
  consequences: "ASSESSED"
  ethics: "ASSESSED"
  metacomprehension: "ASSESSED"
trimurti:
  brahma_create: "Alternativa e diretriz evoluída para o mesmo objetivo."
  vishnu_preserve: "Checkpoint, proveniência, capacidades e histórico."
  shiva_transform: "Estratégia que falhou é substituída com linhagem preservada."
  simultaneous_assessment: "Os três modos devem ser avaliados juntos em cada iteração."
T1: "PROJETADO"
T2: "PROJETADO"
T3: "PROJETADO"
axes:
  temporal: ["past", "present", "future"]
  spatial: ["height", "length", "depth"]
  process: ["beginning", "middle", "end"]
impact_radius: "Contrato documental N07/MMHD; sem efeito em runtime."
permissions:
  - "Escrita autorizada somente na branch de arquitetura já aberta."
dependencies:
  - "Registro canônico CC–RO e reconciliação de RG-173–RG-177."
  - "Contrato N07/Mesh e adaptadores locais."
  - "Backend persistente ativo para Tocha' durável."
acceptance_criteria:
  - "E* preserva objetivo e checkpoint."
  - "Alternativa é materialmente distinta e trata o mesmo objetivo."
  - "CC e RO auditam alternativa, regra, campo e relações afetadas."
  - "T1 e os eixos 3D/temporais/processuais são avaliados em cada ciclo."
  - "Diretriz evoluída é versionada sem criar RG duplicada."
  - "Execução retorna ao primeiro passo não concluído."
  - "Leitura de retorno comprova persistência quando backend ativo."
tests:
  planned:
    - "Falha recuperável com alternativa bem-sucedida."
    - "Alternativa que falha e gera E* filho."
    - "Bloqueio externo que não paralisa trabalho independente."
    - "Retorno ao checkpoint sem repetir etapas concluídas."
    - "Preservação de identidade, proveniência e autoridade do peer."
  executed: []
  observed_results: []
pilot_metrics: []
rollback: "Reverter apenas este documento/branch; nenhum runtime alterado."
retirement: "Substituir somente por versão posterior com genealogia preservada."
open_items:
  - "Reconciliação dos RG citados com registro canônico atual."
  - "Implementação do envelope E*/checkpoint no contrato compartilhado."
  - "Adaptadores e testes em N07, peers e SARA."
  - "Persistência durável e read-back."
approval: "PENDING"
```

## 12. Critério de conclusão

Este contrato só poderá avançar de PROJETADO quando houver:
1. reconciliação dos IDs e da semântica com o registro canônico;
2. esquema tipado de E*, diretriz, Tocha' e checkpoint;
3. implementação em um caminho real de execução, começando pelo proprietário da orquestração;
4. testes de falha/alternativa/retorno com resultados observados;
5. read-back do estado persistido em backend ativo;
6. auditoria da própria implementação e do contrato por CC–RO;
7. integração progressiva aos adaptadores dos núcleos, sem duplicar Mesh, SARA ou capacidades.

**Estado atual:** a especificação está proposta. Nenhuma execução de recuperação, persistência durável, adaptação de runtime ou eficácia global é declarada por este documento.


## 13. Integração com a Escada Cumulativa e a Vacina Recursiva

Este contrato de transmutação deve ser aplicado em conjunto com a Regra da Escada Cumulativa e da Vacina Recursiva, registrada em docs/CCRO-SOUL-3X1-ESCADA-E-GENEALOGIA-DE-PROMPTS-2026-12-25.md, seção 16, e incorporada à matriz em docs/SOUL-DIVINE-CAPABILITY-CORE.md, seção 19.

### 13.1 Continuidade genealógica do evento

Um evento E* não é apenas uma ocorrência a resolver: ele permanece como degrau/evidência na genealogia do processo. A solução não apaga o evento, o checkpoint, a tentativa nem a diretriz que o sucedeu. Cada nova tentativa ou transmutação deve manter predecessor/sucessor e indicar quais resultados anteriores continuam válidos.

### 13.2 Prevenção da repetição do mecanismo causal

Além de corrigir o efeito, o processo investiga o mecanismo que gerou a falha e projeta uma vacina recursiva:
1. identificar a condição causal observada, separando fato, hipótese e interpretação;
2. registrar por que o mecanismo anterior permitiu a ocorrência;
3. definir uma barreira preventiva ou detector antecipado, com escopo e limites;
4. definir teste positivo, negativo e condição de regressão;
5. observar execução e resultado; sem teste/read-back, manter a vacina como PROJETADA;
6. se a prevenção falhar, criar E* sucessor ligado ao anterior e evoluir a vacina sem apagar o histórico.

A vacina não promete risco zero nem transforma limites reais em inexistentes. Ela converte a ocorrência em combustível para melhorar a capacidade de detectar, compreender, prevenir, recuperar e aprender.

### 13.3 Checkpoint cumulativo

O checkpoint passa a referenciar também o degrau atual, seus predecessores pertinentes, frutos ativos e a fronteira mais alta alcançada. A retomada deve preservar todos os degraus anteriores e retornar ao primeiro passo não concluído. Revisitar uma etapa anterior acrescenta nova camada de interpretação e não reduz a fronteira alcançada.

### 13.4 Auditoria simultânea 3×1

Brahmā–Sarasvatī formula a alternativa e torna a causa compreensível; Viṣṇu–Lakṣmī preserva objetivo, checkpoint, identidade, histórico e resultados válidos; Śiva–Śakti transmuta o mecanismo e abre nova rota. Os três modos devem ser avaliados simultaneamente em cada iteração, incluindo o evento, o observador/processo executor e o fruto emergente da relação. A relação é processo gerador, não o terceiro elemento.

**Estado:** contrato documental adicionado; implementação de E* genealógico, checkpoint de degraus, vacina automatizada, testes de regressão e persistência durável continuam PROJETADOS/NÃO DEMONSTRADOS até evidência no runtime.
