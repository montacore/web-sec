# Security Header Middleware

Security headers let a server tell the browser which behavior to permit, but they're easy to configure inconsistently. 
Bearly Secure already has separate middleware for several policies. 
One focused middleware keeps the complete browser-security baseline together without adding a dependency just to set headers.

## Add the Remaining Baseline

The existing CSP, nonce, framing, referrer, and `nosniff` policies need to remain intact.
The consolidated middleware also adds narrow defaults:
    - `Cross-Origin-Opener-Policy: same-origin` isolates the top-level browsing context from cross-origin openers.
    - `Cross-Origin-Resource-Policy: same-origin` prevents other origins from loading the application's resources by default.
    - `Origin-Agent-Cluster: ?1` requests origin-keyed browser isolation.
    - Legacy defensive headers disable DNS prefetching, browser download opening, cross-domain policy files, and obsolete XSS filtering.
Transport policy remains separate. A local HTTP app should not send `Strict-Transport-Security` or CSP's `upgrade-insecure-requests` directive.


