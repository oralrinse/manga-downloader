# mvp2d-20261204 implementation and verification

The Windows executor denied WSL startup with
`Wsl/Service/CreateInstance/E_ACCESSDENIED`. The test build could not start,
so no new CLI pair, `verify-cbz` run, or L7/L8 promotion was produced.
Counts attributed to snapshots below are historical input evidence.

| Domain | Adapter | Series chapters (snapshot) | CBZ pages | CBZ bytes | SHA-256 | L7/L8 | Blocker |
|---|---|---:|---:|---:|---|---|---|
| asuratoons.info | nextflight | 52 | — | — | — | Pending | WSL access denied |
| yaoiflix.fit | nextflight | 17 | — | — | — | Pending | WSL access denied |
| toon-hub.com | nextflight | 8 | — | — | — | Pending | WSL access denied |
| mangamori.dev | nextflight | 266 | — | — | — | Pending | WSL access denied |
| clanmanhwa.com | tcb | 45 | — | — | — | Pending | WSL access denied |
| zinmanga.net | tcb | — | — | — | — | Pending | WSL access denied |
| kunmanga.co.uk | tcb | — | — | — | — | Pending | WSL access denied |
| monomanga.com.tr | nextflight | 24 | — | — | — | Pending | WSL access denied |

The bucket-b evidence and registry both spell the domain `yaoiflix.fit`
(the verification list contains `yaoflix.fit`). Its archived series URL
uses `yaoiflix.nl`, outside the 20-domain allowlist. Test the same public
series path through `yaoiflix.fit` and record the redirect outcome.

The older `oremanga.net` report describes a partial PlainHTML match. The
canonical matrix now records a 120-page L8 result under `plain-html` for
that domain. Oremanga tries PlainHTML before NextFlight, after the other
adapters. This exception preserves the previously verified route.

Archived fixture tests read the local `nextflight/pages/*.html.gz` files.
A checkout without that evidence skips the archive cases and runs the
embedded parser cases. The historical HTML and result ledgers were left intact.

The existing `regress.sh` default is a six-site representative suite. A
separate invocation with all matrix hosts recorded as live under Tcb is
required for full Madara coverage. Also verify Madara mirrors against their
canonical host and content identity before counting new independent sources.
