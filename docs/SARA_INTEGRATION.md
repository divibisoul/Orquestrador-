# N07 ↔ SARA

## Autoridade

N07 permanece responsável pela orquestração, discovery, roteamento, correlação,
Mesh e recursos de execução. SARA permanece responsável pela regeneração,
auditoria, ética, estratégia, memória, rollback, proveniência e governança do
seu próprio ciclo.

## Configuração

No ambiente do N07:

- SARA_SERVICE_URL=https://<sara-host>
- SARA_SERVICE_TOKEN=<segredo server-side>
- SARA_REQUEST_TIMEOUT=30s

Nenhum segredo deve entrar no repositório.

## Operações registradas

Quando os dois valores de configuração existem, o N07 registra:

- sara.cycle@1.0.0
- sara.audit@1.0.0
- sara.agent.audit@1.0.0
- sara.regenerate@1.0.0
- sara.state@1.0.0
- sara.capabilities@1.0.0
- sara.trace@1.0.0

A descoberta normal do N07 informa essas operações no inventário.

## Execução

`POST /v1/execute` mantém o contrato N07 existente. Para operações SARA, o
input textual é transportado em metadata.sara_input e o resultado completo do
SARA é preservado em metadata.sara_result_json.

No Mesh `/api/soul-mesh`, o gateway aceita payload estruturado para
capacidades `sara.*` e continua usando o contrato SOUL Mesh 1.1.0, HMAC,
correlationId e anti-replay.

## Falha

Se o serviço SARA não estiver configurado, as operações `sara.*` não são
registradas. Não existe fallback falso.

Quando configurado e indisponível, o N07 retorna a falha real do transporte e
mantém trace/correlation para diagnóstico.

## Auditoria comportamental e supervisão do N07

Além da operação direta `sara.agent.audit@1.0.0`, o N07 expõe a operação
composta `soul.specialists.audit@1.0.0`. Ela recebe
`metadata.sara_agent_report_json`, envia o relatório estruturado ao endpoint
SARA `POST /v1/agent/audit` usando o Bearer existente e o mesmo
`correlationId`, e encaminha o resultado de auditoria ao supervisor local
de especialistas do N07.

O supervisor valida a identidade do perfil, o núcleo proprietário, o estado
de auditoria, o hash SHA-256 e a correlação. Um resultado `QUARANTINED`
bloqueia novas tarefas planejadas para aquele especialista. A quarentena é
sticky: um relatório posterior `HEALTHY` ou `DEGRADED` não reativa o agente.
Uma recuperação futura exige fluxo separado, auditável e com aprovação humana.

**Limite atual:** o estado do supervisor é `PROCESS_LOCAL_ONLY`. Reiniciar o
processo N07 perde o estado atual de quarentena nesta versão; por isso, ainda
não deve ser usado como controle persistente de produção. A persistência e a
restauração fail-closed devem ser implementadas e testadas antes de promover
essa função para ONLINE.

O planejador `soul.specialists.plan@1.0.0` organiza dependências em ondas
paralelizáveis, mas retorna `executionEligible=false` e `NOT_EXECUTED`.
Os dez perfis continuam `DESIGNED/PROJECTED`, com allowlist de ferramentas
vazia. O planejamento não cria nem inicia workers e não deve ser descrito
como execução real.

## Auditoria comportamental de agentes

O N07 registra `sara.agent.audit@1.0.0` apenas quando o proxy SARA está
configurado. A operação recebe `metadata.sara_agent_report_json` como objeto
JSON serializado, encapsula-o em `{"report": ...}` e encaminha para
`POST /v1/agent/audit` usando o Bearer já existente e o mesmo
`correlationId`.

SARA audita o relatório e persiste um resumo/sha no seu DecisionTrace. O
resultado completo é devolvido ao N07 em `metadata.sara_result_json`.
A operação não inventa telemetria: o relatório deve ser derivado de eventos
reais do runtime. Uma decisão `QUARANTINED` é uma recomendação auditável; a
suspensão efetiva do agente permanece sob o controle autorizado do N07.
