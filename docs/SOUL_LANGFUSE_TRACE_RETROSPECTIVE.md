# Langfuse — verificação local da projeção dos rastros N07

**Estado:** candidato local, código fonte original/restaurado, evidência nativa;
nenhuma publicação/deploy/alteração de banco.

Origem [N07 PR #112](https://github.com/divibisoul/Orquestrador-/pull/112):
Gitlink recuperado `integrations/external/langfuse`, versão histórica
`f75c661dbe8c6b85523c81486b39e8403ac2c141`, URL original
https://github.com/langfuse/langfuse.git. O arquivo utilizado,
`packages/shared/src/server/otel/utils.ts`, SHA256
`99eff9a6b40968beaf79507610941b133f7f67e96ee62d1f937625e957d3d3d9`, Git blob
`4b31011859208d211fd4e57ffed9c35c6b333d02`, está fora das pastas ee e é
MIT Expat. Os demais arquivos/licenças mantêm a proveniência original.
A função nativa `validateOtelSpanIds` foi executada com Node 24,
TypeScript original verificado por hash antes de remover apenas as
anotações de tipo. Nenhum servidor Langfuse, SDK remoto, modelo LLM,
rede externa ou banco foi iniciado. Esta é uma manifestação real da
função de validação, não do conjunto completo do produto.

## FPLR e relações

- F-LANGFUSE-01: N07 possui recorder canônico de spans em processo;
  Clareira e Vagus preservam sua autoridade/transportes já existentes.
  O mecanismo complementar valida a projeção local, sem segundo
  recorder, sem publicar a projeção em destino externo.
- P-LANGFUSE-01: geração (registro N07), sustentação (identidade,
  integridade do escopo e proteção de conteúdo), transformação
  (projeção e prova de forma nativa). O resultado retorna ao status
  autenticado do N07, sem alterar efeitos do cálculo.
- L-LANGFUSE-01: a função upstream aceita strings conversíveis,
  não valida a norma de tamanho hexadecimal ou valor não zero.
  Portanto o adaptador N07 separa pré-validação estrita de identidade/
  cronologia, da verificação estrutural Langfuse.
- R-LANGFUSE-01: aceitar IDs hexadecimais não zero de 16 bytes (trace)
  e 8 bytes (span); retirar apenas prefixo de representação conhecido
  `n07-` na projeção, nunca no registro original; recusar duplicatas
  de trace/span e timestamps não positivos ou invertidos. Preservar
  o resultado canônico ainda que a projeção seja recusada.
- R-LANGFUSE-02: manter apenas IDs válidos, tempos, rótulo fixo
  e código de resultado na projeção; não exportar nomes arbitrários,
  texto de erro, payload, dados de usuário, chaves ou credenciais.
  Usar as estruturas array de resource/scope/span/event, verificar
  contagens e hash upstream, retornar digest da projeção e as razões
  de rejeições agregadas, não o conteúdo das entradas.
- R-LANGFUSE-03: 256 últimos registros por consulta, número de
  registros omitidos indicado explicitamente; 1 MB de entrada,
  64 KiB de resposta, dois processos de validação em concorrência,
  prazo 3 s. Não confundir limite de observação com desaparecimento
  do passado. Sem registro, EMPTY_NO_OBSERVATION; somente shape válida
  com todos os registros observados válidos e sem omitidos é
  VALIDATED. Com excluídos, PARTIAL ou STRICT_REJECTED;
  fonte/bridge ausente/inválido, UNCONFIRMED; forma rejeitada,
  NATIVE_SHAPE_REJECTED. Default desativado sem nova leitura.
- Fruto: auditoria explícita no endpoint já existente `/status`
  (bearer obrigatório), não nova ação que publica dados nem estado
  paralelo. O N07 aceita rastros legados não hexadecimais para sua
  própria operação; preserva-os, mas não permite que esse fato
  signifique compatibilidade OTLP. A prova estrutura/identidade
  adicionada não é autorização, segurança multiusuário, entrega,
  persistência ou verificação de toda a telemetria.
- JACÓ-RETRO-01: regressão retroativa do mecanismo de identificação
  de rastros diferenciou o contrato N07 do contrato de saída; CC×CC
  investiga a identidade e forma; RO×RO testa falsos positivos e
  rejeições nativas; CC×RO torna a distinção uma regra executável;
  RO×CC reabre quando a fonte ou observação é limitada. Altura:
  operação→recorder→diagnóstico; comprimento: execução→projeção→retorno;
  profundidade: ID, tempo, versão, limite, hash e semântica da prova.
  Preservação cumulativa: Bijux e NATS permanecem no mesmo candidato.

## Evidências

Em N07 real HTTP local, uma execução neural válida gerou três spans
(3/3 projetados e 0 inválidos pelo validador nativo). Uma segunda
execução com ID legado não hexadecimal não alterou a saída neural:
o trace original permaneceu intacto, mas a auditoria mostrou 6
registros, 5 projetados/1 rejeitado estritamente, 0 defeitos de forma
nos 5. Duas leituras do status retornaram a mesma evidência, sem
criar novos spans. O token inválido recebeu HTTP 401 antes da auditoria.
O Bijux continuou ativo e executou um job real CPU com prova; o
diagnóstico subsequente tinha 9 registros, 8 projetados e 1 excluído.
As duas funções originais de shape foram exercitadas em tests nativos:
3 spans malformados e uma coleção incompatível rejeitados, incluindo
objeto com comprimento patológico; strings arbitrárias demonstraram
o limite semântico da função (shape não garante hex). Teste adicional
com 258 registros verifica limite explícito, zero-ID e ausência de
conteúdo privado no payload da projeção.

## Ativar apenas em instância local autorizada

```sh
git submodule update --init integrations/external/langfuse
git -C integrations/external/langfuse rev-parse HEAD
node --test integrations/langfuse-audit/validate.test.mjs
```

Em Node 24 local, utilizar caminhos absolutos de operador para
`N07_LANGFUSE_NODE` e `N07_LANGFUSE_BRIDGE` (bridge
`integrations/langfuse-audit/validate.mjs`) e o SHA256 do bridge verificado
`N07_LANGFUSE_BRIDGE_SHA256`. Proteger arquivos e diretórios contra
gravação não autorizada (hash não equivale a assinatura/isolamento).
Sem estas variáveis, modo anterior preservado; configuração incompleta
falha claramente. O processo Node recebe só o JSON derivado pela entrada
padrão, sem shell, herdando somente LANG, sem dados de credenciais.
A verificação do arquivo TypeScript original antecede a execução.
Reverter removendo as variáveis na instância local.

Não há envio OTLP, implantação da plataforma Langfuse, ingestão de
LLM, avaliação de qualidade, dashboard Langfuse ou garantia de
distribuição/armazenamento; o estado local do recorder mantém seus
limites e não substitui Clareira. Antes de qualquer envio real futuro,
verificar autorização/escopo, identidade, retenção, destino e segurança.
