# SOUL/Aeternum — Pesquisa de ferramentas externas e oportunidades de evolução

**Data de corte:** 20/12/2026  
**Escopo:** repositórios públicos do GitHub, documentação oficial dos projetos e documentação oficial fora do GitHub.  
**Estado:** pesquisa arquitetural; nenhuma ferramenta desta lista foi ativada em produção por este documento.

## 1. Resultado principal

A inspeção do N07 mostra que o projeto já possui uma camada extensa de integração externa: 16 upstreams catalogados, adaptadores explícitos, um gateway de artefatos e um plano de observabilidade com OpenTelemetry Collector, Prometheus e Grafana. Portanto, a oportunidade não é simplesmente adicionar mais frameworks de agentes. É fechar lacunas de **telemetria real, avaliação adversarial, segurança, durabilidade e memória com proveniência**.

Há uma distinção técnica importante: o repositório já declara OpenTelemetry e executa um Collector local, mas o arquivo `observability/tracing.go` implementa um recorder local em memória. A auditoria forense do próprio projeto também adverte que isso não deve ser apresentado como exportador OTel. A integração prioritária é ligar o SDK Go ao Collector existente, não instalar outro sistema de observabilidade.

## 2. Ferramentas recomendadas por função

| Prioridade | Ferramenta | Função no SOUL | Recomendação |
|---|---|---|---|
| P0 | [OpenTelemetry Go](https://github.com/open-telemetry/opentelemetry-go) | Instrumentação real de traces e métricas | Prototipar primeiro; completar o caminho que já existe |
| P0 | [Promptfoo](https://github.com/promptfoo/promptfoo) | Testes de prompts, agentes, RAG e red team | Adicionar ao CI como ferramenta de desenvolvimento |
| P1 | [NVIDIA Garak](https://github.com/NVIDIA/garak) | Scanner de vulnerabilidades de LLM | Rodar isolado contra staging e modelos de teste |
| P1 | [Temporal Go SDK](https://github.com/temporalio/sdk-go) | Execução durável e recuperação de workflows | Prototipar contra a lacuna de estado PROCESS_LOCAL_ONLY |
| P1 | [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) | Interoperabilidade tipada de ferramentas | Prototipar atrás do N07/Mesh e das allowlists |
| P1 | [Arize Phoenix](https://github.com/Arize-ai/phoenix) **ou** [Langfuse](https://github.com/langfuse/langfuse) | Traces, avaliação, anotação humana e experimentos | Fazer bake-off; não instalar ambos inicialmente |
| P2 | [Graphiti](https://github.com/getzep/graphiti) | Grafo temporal de conhecimento | Avaliar como índice subordinado ao SARA |
| P2 | [Qdrant](https://github.com/qdrant/qdrant) | Busca vetorial híbrida | Benchmark contra backend atual e pgvector |
| P3 | [Google ADK Go](https://github.com/google/adk-go) | Framework Go para agentes | Não adotar agora; sobreposição elevada |
| P3 | [LiteLLM](https://github.com/BerriAI/litellm) | Gateway de modelos | Permanece condicional; N02 já tem Gemini/Ollama |

### Por que essas escolhas

**OpenTelemetry Go — maior retorno estrutural imediato.** O repositório já tem atributos de trace definidos, correlação de negócio e Collector local. Falta provar spans reais atravessando N07, chamadas de provider e handoffs. A instrumentação deve preservar `correlationId` como correlação de negócio e usar trace/span context para propagação técnica.

**Promptfoo + Garak — avaliação independente.** Os dez perfis especializados precisam de testes de competência, estabilidade e prompt injection. Promptfoo serve para regressões e comparação sistemática; Garak acrescenta probes de segurança. Nenhum dos dois substitui autorização determinística, sandbox ou atestação de execução.

**Temporal — resolver durabilidade, não substituir N07.** O supervisor especializado foi descrito como `PROCESS_LOCAL_ONLY`. Isso é insuficiente para quarentena persistente. Antes de introduzir Temporal, comparar seu custo operacional com persistência transacional no armazenamento já governado pelo SARA. Se adotado, Temporal executa workflows; N07 continua sendo o plano de controle.

**Phoenix versus Langfuse — escolher um painel, não duas autoridades.** Ambos oferecem observabilidade e avaliação de aplicações de IA. Phoenix tem um fluxo forte de traces → avaliadores → datasets → experimentos. Langfuse acrescenta gestão de prompts e funcionalidades de gateway. O metadado de licença do repositório inteiro de ambos aparece como `NOASSERTION`; fazer revisão de licenças por pacote/edição antes de qualquer implantação.

**Graphiti e Qdrant — apenas sob SARA/N05.** Graphiti pode representar fatos e relações com temporalidade e proveniência. Qdrant oferece busca densa/esparsa e fusão híbrida. Ambos só devem entrar se testes demonstrarem ganho mensurável sobre o que já existe. Não criar uma segunda memória canônica nem um segundo banco vetorial sem benchmark.

**MCP Go SDK — padrão de integração, não novo plano de controle.** Pode oferecer uma interface comum para ferramentas externas. Toda chamada continua sujeita ao gateway N07, identidade do agente, allowlist por operação, limites, autenticação, timeout, rastreamento e auditoria SARA.

## 3. Ferramentas já catalogadas no SOUL — não duplicar

A matriz anterior já registra 16 upstreams: Superpowers, SuperAGI, LangGraph, CrewAI, Microsoft Agent Framework, OpenHands, MetaGPT, AgentScope, Letta Code, Browser Use, SmolAgents, Pydantic AI, LlamaIndex, DSPy, Whisper e Kokoro. Eles permanecem sujeitos ao estado de seus adapters e às provas de execução; estar catalogado ou ter adapter não significa estar ativo.

O inventário anterior também já classificou LiteLLM como condicional. Esta pesquisa mantém essa decisão até que uma limitação concreta do provider layer N02 seja demonstrada.

## 4. Arquitetura-alvo de sinergia

```text
N01–N06 (capacidades nativas e especialistas)
              |
              v
       N07 / Soul Mesh
   identidade • roteamento • DAG
   budgets • deadlines • cancelamento
              |
       +------+--------------------+
       |                           |
       v                           v
 OpenTelemetry                 MCP gateway
 traces/metrics                tools/resources
       |                           |
       v                           v
 Collector -> Phoenix         allowlists por agente
 ou Langfuse                  sandbox e auditoria
       |
       v
 SARA: DecisionTrace • Provenance • memória canônica
       |
       v
 Promptfoo + Garak + testes determinísticos
       |
       v
 promoção versionada / rollback / revisão humana
```

Temporal pode ser introduzido no N07 para durabilidade se o protótipo superar a alternativa de persistência existente. Graphiti/Qdrant só entram por trás dos owners SARA/N05. Nenhuma dessas ferramentas recebe autoridade autônoma para alterar lifecycle, prompts ou memória canônica.

## 5. Plano de execução proposto

1. **P0 — observabilidade real:** instrumentar o recorder Go com OpenTelemetry SDK; exportar para o Collector já existente; testar correlação e redaction.
2. **P0 — avaliação de especialistas:** criar dataset de competência e regressão dos dez prompts; executar Promptfoo em CI; separar critérios objetivos de avaliadores LLM.
3. **P1 — segurança adversarial:** executar Garak em ambiente isolado; traduzir achados críticos em testes determinísticos.
4. **P1 — durabilidade:** comparar Postgres/SARA com Temporal para estado do supervisor, quarentena e recuperação de tarefas.
5. **P1 — interoperabilidade:** protótipo MCP Go SDK com um servidor de leitura sem efeitos colaterais, sob allowlist.
6. **P1 — observabilidade visual:** bake-off Phoenix vs Langfuse com os mesmos traces e dataset; selecionar no máximo um.
7. **P2 — memória:** benchmark Graphiti e Qdrant contra o backend atual antes de qualquer decisão.

## 6. Portões de segurança e promoção

- Nenhuma dependência nova de produção sem licença por componente, SBOM, revisão de vulnerabilidades, pin de versão e rollback.
- Nenhum agente recebe ferramentas por padrão; permissões são por agente e por operação.
- Nenhum conteúdo de ferramenta, página web, issue ou arquivo externo pode sobrepor o system prompt.
- Toda chamada de ferramenta gera evidência observada no gateway, não autodeclaração do agente.
- Quarentena é persistente, sticky e aplicada pelo owner de lifecycle; auditor recomenda, não se autoexecuta.
- Traces não armazenam segredos, tokens, prompts sensíveis ou dados pessoais sem classificação e redaction.
- Métricas de qualidade incluem precisão, cobertura, regressão, custo, latência, retrabalho, falsos positivos e robustez adversarial.
- `REAL` só é usado com evidência verificável; caso contrário `PROJECTED`, `BLOCKED` ou `UNMEASURABLE`.

## 7. Fontes oficiais consultadas

- OpenTelemetry Go: https://github.com/open-telemetry/opentelemetry-go
- OpenTelemetry Collector: https://github.com/open-telemetry/opentelemetry-collector
- Promptfoo: https://github.com/promptfoo/promptfoo
- NVIDIA Garak: https://github.com/NVIDIA/garak
- Temporal Go SDK: https://github.com/temporalio/sdk-go
- Temporal Durable Execution: https://docs.temporal.io/durable-execution
- MCP Go SDK: https://github.com/modelcontextprotocol/go-sdk
- MCP Authorization: https://modelcontextprotocol.org/specification/2026-07-28/basic/authorization
- Arize Phoenix: https://github.com/Arize-ai/phoenix
- Langfuse: https://github.com/langfuse/langfuse
- Graphiti: https://github.com/getzep/graphiti
- Qdrant: https://github.com/qdrant/qdrant
- Qdrant Hybrid Search: https://qdrant.tech/documentation/search/hybrid-queries/
- LiteLLM: https://docs.litellm.ai/docs/proxy/virtual_keys
- Google ADK Go: https://github.com/google/adk-go
- LangGraph: https://github.com/langchain-ai/langgraph

## 8. Limites da pesquisa

Esta é uma pesquisa ampla e direcionada por categorias e repositórios relevantes, não uma garantia de ter examinado literalmente cada repositório ou página da internet. Foram priorizados upstreams oficiais, documentação primária, atividade do repositório, licença declarada e compatibilidade com os contratos já existentes do SOUL. O inventário deve ser revalidado antes de cada adoção, pois versões, licenças e manutenção mudam.
