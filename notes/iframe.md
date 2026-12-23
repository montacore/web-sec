# Sandboxing `iframe` Elements

An iframe embeds another webpage _inside the current page_. Third-party widgets, ads, maps, and videos often use iframes, but an unrestricted iframe can give the embedded page waaaaaay more browser capabilities than it actually needs. 

The HTML `sandbox` attribute removes capabilities from one embedded document. 

```html
<iframe src="/shipping-widget.html" sandbox="allow-scripts"></iframe>
```

if the sandbox is empty, all restrictions are applied by default. Alternately, you can grant back specific capabilities with space-separated keywords, for example:

- `allow-scripts` lets the framed page run Javascript
- `allow-same-origin` preserves the framed page's real origin, which may restore access to its cookies and local storage. If the frame and parent are same-origin, it also lets their scripts access each other's documents. 
- `allow-forms` lets the framed page submit forms.
- `allow-popups` lets the framed page open new windows.

As always, follow the principle of least privilege: only grant the permissions that the embedded page actually needs!

> DANGER Don't combine `allow-scripts` and `allow-same-origin` for same-
> origin untrusted content.
> Together, those permissions can let the embedded document remove its
> own `sandbox` attribute, making the sandbox useless.
