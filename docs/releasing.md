# Releasing F12

Versions follow [SemVer](https://semver.org); the exact contract is in the [design](phase-0-design.md#6-semver-contract).

## The release keys

Two keys may sign: the current one and a spare. Their public halves are in `deploy/release-keys.txt`;
builds without a key there cannot update themselves. The private halves exist only inside
password-protected disk images, stored in two different places.

To replace a lost or stolen key, create a new one on a Mac you trust:

```sh
hdiutil create -size 10m -fs HFS+ -volname F12KEY -encryption AES-256 f12-key.dmg
hdiutil attach f12-key.dmg
go run ./cmd/f12-release keygen -key /Volumes/F12KEY/f12-release.key
hdiutil detach /Volumes/F12KEY
```

Replace the old line in `deploy/release-keys.txt` with the printed one and release a version signed
with the other key. Installations that have not updated yet still trust the old key.

## Every release

0. Run `node scripts/pin-images.mjs`. If a base image has a newer build, `--write` takes it, for the fixes in it.
1. Set `VERSION`, and `ENGINE` if Envoy or the WAF module changed. Move the notes in `CHANGELOG.md` to the new version.
2. Merge `release` to `main`, bring the public copy up to date with `git archive`, and tag `vX.Y.Z` there.
   This also builds and publishes the images. It has no access to the release key.
3. Build the programs and the packages for Proxmox from the tag, on a machine you trust with Docker:
   ```sh
   scripts/release.sh dist
   cp deploy/lxc/f12-lxc.sh dist/
   ```
4. Open the disk image with the key (`hdiutil attach f12-key.dmg`) and sign. `notes.md` is what users see in F12:
   ```sh
   go run ./cmd/f12-release sign -key /Volumes/F12KEY/f12-release.key -dir dist \
     -version "$(cat VERSION)" -engine "$(cat ENGINE)" -changelog notes.md
   ```
5. Create a GitHub release for the tag with everything in `dist`: both programs, both packages, `f12-lxc.sh`, `manifest.json`,
   `manifest.sig`, `SHA256SUMS` and `SHA256SUMS.sig`. Keep **Set as the latest release** on: the Proxmox script installs that one.

A manifest is valid for 180 days. Sign again with the same version if a release stays current for longer.

### Test the Proxmox script

`test/lxc/shared.sh PACKAGE` runs two hosts with one address and a real Keepalived, and counts the requests that fail while the address moves.
`test/lxc/run.sh PACKAGE KEYTOOL` installs, updates and breaks F12 on the machine it runs on, with stand-ins for the commands of
Proxmox. Use a virtual machine that you can throw away. `test/lxc/lxc-pct.sh` uses real LXC containers made from the template of Proxmox instead,
which also shows the updates of Debian and what `harden` leaves, and `refresh ID` with its way back. What none of them shows is Proxmox itself: also create one real container.
`test/upgrade/run.sh` tests the images, including one container, two containers and several hosts with PostgreSQL.

## New firewall rules

Rules have their own releases, so they reach installations without an update of F12. Look for a new version of the
[OWASP Core Rule Set](https://github.com/coreruleset/coreruleset/releases) every month, and when it announces a fix.

1. Download `coreruleset-VERSION-minimal.tar.gz` and its `.asc`, and check the signature with the project's key
   `36006F0E0BA167832158821138EEACA1AB8A6E72`: `gpg --verify FILE.asc FILE`.
2. Put the version, the checksum of the file and the commit of the tag in `scripts/fetch-rules.sh`, then run the rule
   set's own tests. Each request in the list of known differences needs a reason:
   ```sh
   scripts/fetch-rules.sh /tmp/crs /tmp/crs-tests
   F12_RULES=/tmp/crs F12_RULES_TESTS=/tmp/crs-tests/tests/regression/tests go test -tags no_fs_access ./internal/waf
   ```
3. Sign. `-min` is the oldest F12 whose tests pass with these rules; add `-urgent` if they close a serious gap:
   ```sh
   go run ./cmd/f12-release rules -key /Volumes/F12KEY/f12-release.key -dir /tmp/crs -min 0.1.0 -changelog notes.md
   ```
4. Create a GitHub release with the tag `rules-VERSION` and the file `/tmp/crs/f12-rules-VERSION.tar.gz`. Switch **Set as
   the latest release** off, as that is for F12 itself.

F12 offers the new rules under **Attacks**. They report for seven days beside the old ones before they protect.

## New virtual patches

They have their own releases too. Look at the [CrowdSec hub](https://github.com/crowdsecurity/hub) every week or two.

1. Choose in `cmd/f12-patches/chosen.json` which ones to take. Then make the list from a copy of the hub, with a higher version, and read the
   difference: `go run ./cmd/f12-patches /tmp/hub 1.1.0`. Numbers of patches never change.
2. `F12_RULES=/tmp/crs go test -tags no_fs_access ./internal/patch ./internal/waf/...` sends every attack of the hub, and ordinary requests.
3. Sign. `-min` is the oldest F12 that understands these patches:
   ```sh
   go run ./cmd/f12-release patches -key /Volumes/F12KEY/f12-release.key -dir dist -min 0.1.5 -changelog notes.md
   ```
4. Create a GitHub release with the tag `patches-VERSION` and that file, with **Set as the latest release** off.

## If a release is bad

Installations that cannot start it go back by themselves. For any other fault, publish a higher
version; F12 never installs an older one.
