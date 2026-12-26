# Auditoria CC–RO da Persistência Tocha' — N07, N01 e SARA

- Versão: 0.1.0
- Estado: **REAL — inspeção de código e estado do projeto; PROJETADO — alternativa de engenharia**
- Data: 2026-12-23
- Branch de documentação: `architecture/divine-capability-core-2026-12-23`
- Relacionado: `docs/SOUL-DIVINE-CAPABILITY-CORE.md` e `docs/CCRO-RECURSIVE-ERROR-TRANSMUTATION.md`
- Não cria RG nova e não altera runtimes.

## 1. Objetivo invariável

Garantir que uma execução do SOUL produza um registro de evidência/Tocha' que:
1. preserve identidade, trace, correlation, operação, resultado e proveniência;
2. diferencie execução concluída de persistência concluída;
3. permita verificar o registro por leitura de retorno;
4. mantenha um ponto de continuidade recuperável sem repetir a operação já executada;
5. evolua a diretriz após cada falha, mantendo a genealogia.

## 2. E* observados

### E*-N07-EXEC-001 — erro de persistência descartado

**Evidência:** `backend/backend.go`, função `Server.execute`, chama `s.Store.RecordRun(...)` com descarte explícito do erro (`_ =`) e responde HTTP 200 com o resultado da operação. A implementação não distingue uma execução bem-sucedida de um registro de execução que falhou.

**Impacto:** a resposta pode indicar sucesso da operação sem informar que a trilha de evidência não foi gravada. Isso viola a separação entre execução, gravação e verificação. A chamada `RecordRun` usa `Prefer: return=minimal`; não existe read-back nessa rota.

**Estado:** REAL — inspeção do código-fonte em `main`.

### E*-N07-COG-002 — ausência de store tratada como sucesso silencioso

**Evidência:** `cognitive/loop.go`, `recordStep`, retorna `nil` quando `store == nil` ou `!store.Configured()`. O chamador só transforma a observação em falha quando `recordStep` retorna erro e a observação era bem-sucedida.

**Impacto:** o ciclo cognitivo pode seguir sem persistir a observação, sem necessariamente expor que o registro foi omitido.

**Estado:** REAL — inspeção do código-fonte em `main`.

### E*-N01-HORTA-003 — HortaCore não é persistência durável

**Evidência:** `src/core/hortaCore.ts` declara explicitamente que HortaCore não é persistência em disco; utiliza `Map`, changelog em memória e limites de retenção.

**Impacto:** a ponte `rgo.hortacore.store` preserva a evidência na instância viva, mas não prova sobrevivência a reinício ou substituição do processo.

**Estado:** REAL — inspeção do código-fonte de N01.

### E*-SARA-RGO-004 — ledger RGO é encadeado, mas em memória

**Evidência:** `src/sara/rgo/engine.py` mantém `_records`, `_chain`, `_stage_records` e `_stage_chain` como listas da instância. Os hashes verificam a cadeia dentro da instância, mas o código inspecionado não demonstra gravação durável ou recuperação após reinício.

**Impacto:** integridade de cadeia em memória não equivale a persistência externa.

**Estado:** REAL — inspeção do código-fonte de SARA.

### E*-SUPA-005 — backend Supabase indisponível

**Evidência:** a consulta do projeto associado retornou estado `INACTIVE`. O schema `public.n07_runs` existe em migration versionada e possui `trace_id` único; porém, não houve operação de banco nem leitura de retorno nesta sessão.

**Impacto:** não é possível demonstrar persistência operacional por Supabase neste momento. A existência da migration não demonstra que o banco está ativo ou que a migration está aplicada no projeto.

**Estado:** REAL — estado de projeto retornado pelo conector; operação de persistência NÃO DEMONSTRADA.

### E*-AGENT-006 — caminho de arquivo presumido incorreto

**Observação:** a primeira leitura tentou `backend/supabase_store.go` e recebeu 404. Em vez de encerrar, a busca pelo símbolo `RecordRun` localizou `backend/supabase.go`, que foi lido e usado na análise.

**Impacto:** nenhum arquivo foi alterado por essa tentativa. O erro foi recuperado por mudança de estratégia de busca.

**Estado:** REAL — erro de localização da ferramenta, recuperado por rota alternativa.

## 3. Busca de alternativas para o mesmo objetivo

### Alternativa A — Supabase com read-back

A migration existente define `n07_runs.trace_id` como `UNIQUE`. O caminho proposto é:
1. gravar o registro;
2. consultar a linha pelo `trace_id`;
3. confirmar correspondência de identidade e campos essenciais;
4. só então declarar `SUPABASE_READBACK_VERIFIED`.

A chamada HTTP POST com resposta mínima não é prova suficiente de read-back. A implementação atual de `SupabaseStore` não contém método de verificação de leitura.

**Adequação:** alta para ledger consultável quando o projeto estiver ativo e a tabela/migration estiverem efetivamente aplicadas.

**Estado:** PROJETADO; bloqueado pela inatividade observada do projeto.

### Alternativa B — journal append-only local com hash chain

Proposta aditiva: criar um journal local configurado explicitamente por `N07_TOCHA_DIR`, com:
- escrita append-only;
- permissões restritas;
- sequência e hash encadeado;
- `fsync`;
- leitura de retorno e verificação da cadeia;
- um único escritor por diretório;
- nenhum fallback silencioso para diretório temporário.

O estado seria `LOCAL_JOURNAL_READBACK_VERIFIED`, nunca automaticamente “durável entre implantações”. A durabilidade externa só pode ser elevada quando o diretório for comprovadamente um volume persistente do ambiente de implantação e o teste de reinício for executado.

**Adequação:** alternativa local para preservar continuidade quando Supabase estiver indisponível, desde que exista volume persistente e política de backup.

**Estado:** PROJETADO; não implementado nem testado.

### Alternativa C — Storacha/Web3 Storage como artefato imutável

O adaptador `backend/storage.go` oferece upload de conteúdo e consulta de disponibilidade por CID. Isso pode guardar artefatos imutáveis e fornecer um identificador de conteúdo.

**Limite:** um CID por registro não cria, sozinho, um índice mutável nem um ponteiro confiável para a cabeça atual da Tocha'. Também não foi demonstrado que o serviço esteja configurado no runtime. Dados de execução não devem ser enviados a terceiro sem política explícita de minimização, autorização e proteção.

**Adequação:** possível espelho de artefatos, não substituto completo e automaticamente selecionável para o ledger/checkpoint.

**Estado:** HIPÓTESE de fallback parcial; configuração e read-back real não demonstrados.

### Alternativas recusadas como prova de durabilidade

- **N01 HortaCore:** memória de processo; útil como cache/observação, não como ledger durável.
- **SARA RGOEngine/ProvenanceTracker:** listas e cadeias em memória na implementação examinada; úteis para processamento e verificação em execução, não prova de persistência após reinício.
- **GitHub:** versiona código e documentos, mas não substitui o armazenamento operacional de cada execução.

## 4. Diretriz evoluída proposta

Para N07, o caminho de execução deve separar três resultados:

1. `execution_status`: resultado da operação principal.
2. `tocha_status`: estado da gravação e da verificação da evidência.
3. `resume_status`: se há checkpoint recuperável sem repetir a operação principal.

Estados propostos para `tocha_status`:
- `SUPABASE_READBACK_VERIFIED`
- `LOCAL_JOURNAL_READBACK_VERIFIED`
- `ARTIFACT_READBACK_VERIFIED` (com índice/head ainda separado)
- `BLOCKED_NO_VERIFIED_PERSISTENCE`
- `FAILED_ALL_CONFIGURED_BACKENDS`

Regras:
- Não descartar erro de persistência.
- Não repetir automaticamente a operação de negócio só porque a gravação falhou.
- Preservar trace/correlation e a saída já produzida.
- Se a gravação falhar, abrir E* filho para a etapa de persistência e procurar alternativa de armazenamento para o mesmo registro.
- A rota local só pode ser usada se explicitamente configurada; não criar fallback em `/tmp`.
- A resposta deve declarar separadamente sucesso da operação e estado da Tocha'.
- O estado `*_READBACK_VERIFIED` significa que o conteúdo foi lido de volta e conferido; não prova, sozinho, redundância, backup ou sobrevivência a perda total do host.

## 5. Autoaplicação CC–RO e eixos

- **CC:** comparou o objetivo de continuidade com os caminhos reais de N07, N01 e SARA; distinguiu armazenamento, observação, cache, ledger e artefato.
- **RO:** detectou a discrepância entre execução e persistência; procurou alternativas; recusou tratar memória em processo como durabilidade; preservou a alternativa como projeto enquanto faltam condições.
- **Autoaplicação:** a falha de localização E*-AGENT-006 foi corrigida por busca sem inventar caminho; o estado da própria análise permanece limitado pelas fontes efetivamente lidas.
- **Trimurti simultânea:** Brahma formula o journal/read-back; Vishnu preserva registros, identidade e estado; Shiva transforma a rota de persistência que falhou. Nenhum modo apaga os outros.
- **Altura:** distinguir execução, write-ack, read-back e durabilidade de implantação.
- **Comprimento:** cobrir N07, N01, SARA, Supabase e armazenamento de artefatos sem confundir propriedade.
- **Profundidade:** inspecionar implementação, schema, testes e limites de runtime.
- **Passado:** preservar versões, hashes e falhas anteriores.
- **Presente:** Supabase INACTIVE; HortaCore/RGOEngine em memória nos códigos examinados.
- **Futuro:** implementar journal/read-back e testar retomada após reinício.

## 6. Próximo toque e checkpoint

O próximo passo de engenharia, sem alterar `main`, é implementar e testar primeiro o registro de execução no N07:
1. remover o descarte silencioso do erro de `RecordRun`;
2. adicionar read-back por `trace_id` conforme a migration existente;
3. adicionar journal local somente sob configuração explícita de volume;
4. registrar o estado da Tocha' no resultado sem confundir com o resultado da operação;
5. testar Supabase indisponível, read-back ausente, journal válido, journal corrompido e retomada sem reexecutar a operação;
6. depois integrar os adaptadores dos peers, mantendo N01 como dono de HortaCore e SARA como dona do RGOEngine.

**Checkpoint:** documentos CC–RO em branch isolada; PR #169 Draft; nenhuma alteração de runtime; nenhum merge/deploy; nenhum teste de runtime executado. O próximo passo não deve reexecutar nem substituir as inspeções já concluídas.

## 7. Fontes de implementação consultadas

- N07 `backend/backend.go`: https://github.com/divibisoul/Orquestrador-/blob/main/backend/backend.go
- N07 `backend/supabase.go`: https://github.com/divibisoul/Orquestrador-/blob/main/backend/supabase.go
- N07 migration `20260901170000_n07_backend.sql`: https://github.com/divibisoul/Orquestrador-/blob/main/supabase/migrations/20260901170000_n07_backend.sql
- N07 `backend/storage.go`: https://github.com/divibisoul/Orquestrador-/blob/main/backend/storage.go
- N07 `cognitive/loop.go`: https://github.com/divibisoul/Orquestrador-/blob/main/cognitive/loop.go
- N01 `src/core/hortaCore.ts`: https://github.com/divibisoul/aeternum-core-29/blob/main/src/core/hortaCore.ts
- N01 `src/core/rgo/RgoHortaCore.ts`: https://github.com/divibisoul/aeternum-core-29/blob/main/src/core/rgo/RgoHortaCore.ts
- SARA `src/sara/rgo/engine.py`: https://github.com/divibisoul/SARA/blob/main/src/sara/rgo/engine.py
- SARA `src/sara/rgo/trinity_processor.py`: https://github.com/divibisoul/SARA/blob/main/src/sara/rgo/trinity_processor.py
- SARA `src/sara/core/provenance.py`: https://github.com/divibisoul/SARA/blob/main/src/sara/core/provenance.py

**Limite:** esta auditoria é de código e estado do projeto consultados. Não prova configuração do ambiente N07 em produção, estado real de volume, deploy, nem persistência operacional.
