# OWASP Top 10: 2025 Vulnerabilities 

## Current Categories
    A01. Broken Access Control - Users can do things they shouldn't be allowed to do. 
    A02. Security Misconfiguration - the system is deployed or configured in an unsafe way.
    A03. Software Supply Chain Failures - Vulnerabilities enter through outdated or compromised third-party libraries or build tools.
    A04. Cryptographic Failures - Sensitive data is exposed because cryptographic protections are missing or misused.
    A05. Injection - Untrusted input is treated as executable instructions.
    A06. Insecure Design - The system's design lacks the controls needed to resist attacks.
    A07. Authentication Failures - The system doesn't reliably verify who a user is.
    A08. Software or Data Integrity Failures - The application trusts software or data without verifying its integrity. 
    A09. Security Logging and Alerting Failures - Attacks happen without triggering the records or alerts needed for a response.
    A10. Mishandling of Exceptional Conditions - Unexpected conditions expose details, bypass controls, or leave the system in a bad state.

#### Tools

##### NoSniff

Missing browser security headers are a concrete example of `A02: Security Misconfiguration`. One of the simplest headers to add is `X-Content-Type-Options:nosniff`

This header tells the browsers to respect a response's declared `Content-Type` instead of guessing from its contents.

This helps prevent security vulnerabilities related to MIME sniffing. For example, without `nosniff`, a browser might treat attacker-controlled content as executable code despite its declared type.

Bearly Secure composes global middleware around its main `http.Handler`. Middleware can set the header before passing the request to the next handler, which applies the policy. 
