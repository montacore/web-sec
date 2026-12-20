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


### OAuth Roles
- Resource owner: The user granting access
- Client: Your application
- Authorization server: Authenticates the user, obtains authorization, and issues tokens.
- Resource server: The API that accepts access tokens and protects the user's data.

#### The Authorization Code Flow
    1. You app creates a one-time `state` value bound to the browser transaction and a PKCE verifier and a challenge.
    2. Your app redirects the browser to the authorization server with the requested scopes, state, and PKCE challenge.
    3. The user authenticates with the authorization server and approves the requested access.
    4. The authorization server redirects the browser back to your registered callback URI with a short-lived authorization code and the `state` value.
    5. You app verifies that `state` matches the browser transaction, then exchanges the code and PKCE verifier for an access token from the authorization server. 
    6. Your app uses the access token to call the resource server.

## Scopes

Scopes define what access you're requesting, for example:

    - `read:user`
    - `email`
    - `repo`
Request the minimum scopes required. Overbroad scopes increase the blast radius if a token is stolen.

##### Token Types

There are two main types of tokens in OAuth 2.0: access tokens and refresh tokens:

- Access tokens: Are typically short-lived and authorize direct calls to a resource server.
- Refresh tokens: Are typically longer-lived and are used to obtain new access tokens without requiring the user to re-authenticate.

## SAML Flow

    1. The user visits the app.
    2. Your app redirects the user to the IdP.
    3. The user logs in with the IdP
    4. The IdP returns a SAML response through the browser to your app's assertion sonsumer service. (its a SAML callback endpoint)
    5. Your app validates the response and assertion before creating a local session. 

## The OIDC flow:

    1. The user visits your app.
    2. Your app generates a fresh `nonce` (a one-time random value) saves it for this login attempt, and redirects the user to the Idp with that `nonce`, `state`d ,and a PKCE challenge.
    3. The user logs in with the IdP.
    4. The IdP redirects back with an authorization code.
    5. You app verifies the callback and exchanges the code for tokens, including an ID token containing that `nonce`.
    6. Your app validates the ID token before creating a local session, checking that its `nonce` matches the value saved for this login. If the `nonce` is missing or different your app rejects the token.

With either protocol, your app shouldn't ask for the users password. The IdP handle authentication; your app validates the result.


### Hardware Tokens

A hardware token is a physical authenticator that proves possession of a secret stored on the device. Some display one-time codes. FIDO security keys instead connect to a computer or phone and use public-key cryptography to sign a challenge.

A `FIDO (Fast IDentity Online)` security key is a specific type of hardware token that works with the `WebAuthn` standard.

#### Asymmetric Cryptography

Unlike TOTP, where the authenticator and server share a secret, a security key uses `asymmetric cryptography`, meaning the sever _never sees the private key_. with FIDO/WebAuthn, the flow looks like this:


User
1. enter username + password
Server 
2. Verify credentials, generate challenge
User
3. tap/insert hardware key, it signs the challenge with its private key
Server
4. Verify signature against its public key
User
5. Session created

The credential's private key stays on the security key. the key receives the challenge, signs it and returns the signature to the server. The server can verify the signature with the public key it has on file, but it can't derive the private key from that signature.

#### Phishing Resistance

FIDO is phishing-resistant, which means a malicious site called `faceb0ok.com` might trick your grandma into typing in her `facebook.com` password, but it can't trick her hardware token into signing a challenge for the wrong domain.


# Choosing an MFA Method

The strongest multi-factor authentication method on _paper_ isn't necessarily the right choice for every situation. You have to balance phishing resistance against device support, cost, user friction, and recovery. Some of the trade-offs are:
    - TOTP is inexpensive, works offline, and runs in widely available authenticator apps. 
    However, its codes can be phished and relayed, and the server has to protect a shared secret.
    - Dedicated security keys use WebAUthn to provide phishing-resistant authentication. They're good for privileged staff and high-risk actions, but the organization has to purchase, provision, replace and support the keys.
    - Passkeys provide similar origin-bound protection to dedicated WebAuthn keys, without always requiring a separate device. They are awesome, but recovery and moving between credential-provider ecosystem can still be challenging.

## Weakest Path Wins

If multiple auth methods are enrolled for an account, its protection is ultimately determined by the **easiest sign-in or recovery path that an attacker can exploit**
If an account accepts TOTP as a fallback, an attacker can target that method, even if the user normally signs in with a passkey.

##### Sources of Over-Privilege

Most systems don't start over-privileged; they become that way over time, often due to laziness or convenience:
    - Roles growing without review
    - Copying permissions from "admin" to save time
    - Combining unrelated responsibilities into a single role.
    - Giving new users bigger roles than they need to avoid friction

##### Least Privilege in Practice

Permissions should be:
    - Explicit: every permission is intentionally granted, not assumed.
    - Minimal: only what the role actually needs to function.
    - Reviewed regularly: permissions that aren't audited will drift over time.

Don't grant a permission just because it might be useful later. Ask one question for every permission:
`What breaks if this permission is removed?`


## Attribute-Based Access Control

- Makes authorization decisions by evaluating facts about a request.
- 
