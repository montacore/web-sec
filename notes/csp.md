# Content Security Policy

A content security policy(CSP) lets a server declare which resources a page is allowed 
to load and execute. A CSP doesn't replace escaping your output, but it can limit the
damage if an injection attack succeeds.

It's set via the `Content-Security-Policy` response header on an HTML page. For example, a weak policy might allow inline scripts:
`{go}Content-Security-Policy: default-src 'self'; script-src 'self' 'unsafe-inline'`

'unsafe-inline' allows every inline `<script>` block and event handler, including ones injected through XSS.

Even an app that server several types of its own assets, embeds a same-origin widget and renders a QR code as a `data:` image could use stricter policy like this: 

`Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; frame-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'`

This policy:
    - Loads scripts and styles only from the app's origin.
    - Allows same-origin images plus `"data:` images.
    - Allow same-origin iframes.
    - Blocks plugins, injected base URLs, and form submissions to other origins.
    - Blocks every inline script because `script-src` contains neither 'unsafe-inline' nor a nonce.
