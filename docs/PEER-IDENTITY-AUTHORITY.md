# N07 — Identidade de peer e autorização de capability

Estado: **PROJETADO NO CÓDIGO DA BRANCH; CONFIGURAÇÃO DE PRODUÇÃO NÃO COMPROVADA**.

## Fronteira protegida

As capabilities `rgo.*` e `ccro.*` não aceitam mais o HMAC compartilhado do Mesh como prova suficiente de identidade. O gateway exige um `PeerIdentityVerifier` que vincule:

- identidade declarada em `source`;
- chave HMAC exclusiva daquele peer;
- destino autorizado;
- capability exata autorizada;
- referência de política/autorização.

A assinatura HMAC cobre o envelope normalizado, incluindo origem, destino, capability, payload, timestamp, nonce e correlation ID. O gateway seleciona a chave pela origem declarada; uma origem falsificada seleciona outra chave e falha na verificação.

## Configuração

O gateway lê `SOUL_MESH_PEER_KEYS_JSON`. Exemplo estrutural — **substitua os valores de segredo por chaves aleatórias exclusivas, nunca use os placeholders**:

```json
{
  "N02": {
    "hmac_secret": "<segredo aleatório exclusivo N02↔N07, mínimo 32 caracteres>",
    "allowed_targets": ["N07"],
    "allowed_capabilities": ["rgo.finding.ingest"],
    "authorization_ref": "AUTHZ-N02-TO-N07-RGO"
  },
  "N05": {
    "hmac_secret": "<segredo aleatório exclusivo N05↔N07, mínimo 32 caracteres>",
    "allowed_targets": ["N07"],
    "allowed_capabilities": ["rgo.finding.ingest"],
    "authorization_ref": "AUTHZ-N05-TO-N07-RGO"
  }
}
```

Regras:
- Não reutilizar a mesma chave entre N02, N05 ou qualquer outro peer.
- Não aceitar `*` em destinos ou capabilities.
- A referência de autorização deve apontar para uma política aprovada e rastreável.
- O segredo correspondente também precisa ser configurado no remetente para assinar o envelope.
- N07 precisa de uma chave própria, aleatória e exclusiva em `N07_MESH_AUTHORITY_ATTESTATION_SECRET` (mínimo 32 caracteres).
- Segredos reais não entram no repositório, manifesto, logs ou documentação.

## Atestação interna N07

Depois de validar o HMAC exclusivo do peer e a allowlist, o gateway assina uma `PeerAuthorityAttestation` com `N07_MESH_AUTHORITY_ATTESTATION_SECRET`. A atestação vincula origem autenticada, destino, capability, referência de autorização, método, correlation ID, timestamp e nonce. Os handlers RGO verificam essa assinatura antes de processar o envelope.

A chave de atestação é exclusiva do serviço N07 e não deve ser compartilhada com os peers. Sem ela, o gateway não libera `rgo.*` nem `ccro.*`; uma chamada direta ao Engine também não consegue fabricar metadados válidos sem a chave.

## Falha segura

- Variável ausente: `rgo.*` e `ccro.*` retornam não autorizado.
- JSON inválido ou credencial incompleta: capacidades sensíveis permanecem bloqueadas.
- HMAC compartilhado legado não substitui a chave exclusiva.
- A exceção local `N07_MESH_ALLOW_UNAUTH_LOCAL` não libera `rgo.*` nem `ccro.*`.
- Os handlers RGO também exigem metadados de identidade/autorização verificados; chamada direta ao Engine sem essa trilha é rejeitada.

## Limites atuais

1. O código de N07 implementa o verificador por peer nesta branch, mas **não há configuração de produção observada**.
2. N02 e N05 ainda precisam usar suas chaves exclusivas ao assinar chamadas para N07; seus helpers atuais não foram atualizados nesta etapa.
3. O verificador prova a identidade do peer imediato. A preservação da autoridade do solicitante original através de intermediários exige delegação explícita e uma atestação assinada.
4. Este mecanismo não substitui TLS/mTLS de transporte.
5. A integração do `CCROReviewRecord` com um verificador confiável no serviço CC–RO continua pendente.

Portanto, esta branch estabelece a fronteira de código e os testes, mas não declara a federação de produção ativa.
