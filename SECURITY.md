# Security policy

**Report a vulnerability privately**, not in a public issue: choose **Security > Report a vulnerability** on GitHub. Include the
version, the steps and the impact. This is a project of one person: answers come
as soon as possible, but no time is promised.

Only the latest release gets fixes. The version of F12 itself and the version of its engine (Envoy)
are separate: an update inside F12 does not renew Envoy, a new container image does.

## What protects an installation

- Updates run only with a valid signature by the offline release key, checked again at every start
- Secrets are encrypted with AES-256-GCM and never returned by the API
- The container needs no root, no capabilities and no writable root file system
- The administration port speaks only HTTPS; sessions are `HttpOnly`, `Secure` and `SameSite=Strict`

## If the release key is lost or stolen

The key lies offline. F12 trusts the public keys that came with the version you run. If a key can no longer be trusted, a security advisory on GitHub says so, and
a new version with other keys must be installed by hand: a new image, or the installer with a file whose checksum the advisory names.
Until then, switch *Look for new versions* off or set `F12_DISABLE_SELF_UPDATE=true`.

## What does not

- Whoever can read `/data` and the encryption key can read every secret. Use `F12_ENCRYPTION_KEY_FILE` to keep them apart
- An ordinary persistence cookie shows visitors the internal address and port of their server, and lets them choose another one of the same pool.
  It opens no other server and passes no check. Choose *Encrypted cookie* for the pool to prevent both
- The administration port has no protection against the open internet beyond login throttling
