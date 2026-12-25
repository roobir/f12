// The compose file for a new host, ready to paste. A test keeps it equal to
// deploy/enterprise/compose.data-plane.yaml.
export const composeFile = (version: string, code: string): string => `\
# An F12 host that only carries traffic; it gets its settings from a control host.
# One per machine. It opens the connection itself, to port 8182 of the control host.
services:
  f12:
    image: ghcr.io/roobir/f12-data-plane:${version.split(".").slice(0, 2).join(".")}
    restart: unless-stopped
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    stop_grace_period: 40s
    tmpfs: ["/run/f12:mode=0700,uid=65532,gid=65532"]
    environment:
      F12_JOIN_CODE: "${code}" # works once; useless after this host has joined
    ports:
      - "80:8080"
      - "443:8443/tcp"
      - "443:8443/udp" # HTTP/3
    volumes: ["f12-host:/data"] # only this host's identity
volumes:
  f12-host:
`;
