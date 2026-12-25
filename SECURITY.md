# Security policy

**Report a vulnerability privately**, not in a public issue: choose **Security > Report a vulnerability** on GitHub. Include the
version, the steps and the impact. Expect a first answer within a week.

Only the latest release gets fixes. The version of F12 itself and the version of its engine (Envoy)
are separate: an update inside F12 does not renew Envoy, a new container image does.

## What protects an installation

- Updates run only with a valid signature by the offline release key, checked again at every start
- Secrets are encrypted with AES-256-GCM and never returned by the API
- The container needs no root, no capabilities and no writable root file system
- The administration port speaks only HTTPS; sessions are `HttpOnly`, `Secure` and `SameSite=Strict`

## What does not

- Whoever can read `/data` and the encryption key can read every secret. Use `F12_ENCRYPTION_KEY_FILE` to keep them apart
- The administration port has no protection against the open internet beyond login throttling
