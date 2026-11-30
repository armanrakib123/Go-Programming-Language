# OpenID Connect (OIDC) — OAuth 2.0-এর ওপর Identity Layer

- **OAuth 2.0** কেবল **Authorization** দেয় (আপনার Google Drive পড়ার অনুমতি)।
- **OpenID Connect (OIDC)** তার ওপর **Authentication** যোগ করে—একটি signed JWT **`id_token`** দিয়ে, যেখানে `sub`, `email`, `iss`, `aud` থাকে!

## OIDC যাচাইয়ের ধাপ (Go ব্যাকএন্ড):
1. `https://accounts.google.com/.well-known/openid-configuration` থেকে `jwks_uri` নেওয়া।
2. Public Key (JWKS) দিয়ে `id_token`-এর RS256/ES256 সিগনেচার ভেরিফাই করা।
3. `iss` (Issuer), `aud` (আপনার Client ID), এবং `exp` চেক করা।
