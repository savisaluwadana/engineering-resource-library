# 04 — Docker networking internals

## Linux bridge model

Each ordinary bridged Linux container has its own network namespace. Docker normally creates a virtual Ethernet pair (veth), moves one end into the container namespace (e.g. eth0), and attaches the other to a virtual software bridge on the daemon host. The bridge switches Ethernet frames between ports. The bridge interface also commonly provides the gateway address used by containers.

```mermaid
flowchart LR
  subgraph host[Linux Docker host]
    H[Host port 8080]
    NAT[Forwarding / firewall / NAT]
    B[Linux software bridge]
    H --> NAT --> B
    B --- VA[host veth A]
    B --- VB[host veth B]
    subgraph a[Network namespace A]
      EA[eth0 172.20.0.2] --- PA[Proxy :80]
    end
    subgraph b[Network namespace B]
      EB[eth0 172.20.0.3] --- PB[API :8080]
    end
    VA --- EA
    VB --- EB
  end
```

The built-in default bridge is commonly docker0. A custom network commonly appears as br- followed by part of its ID. Names/address assignments are implementation details; inspect rather than hard-code them.

## Driver comparison

| Driver | What changes | Typical use |
| --- | --- | --- |
| bridge | Private network on one daemon, virtual interfaces, default NAT | Most single-host applications |
| host | Shares host networking on native Linux; no separate container IP or useful publish mapping | Special latency/port requirements; less isolation |
| none | Only local loopback, no normal external network | Isolated computation |
| overlay | Multi-host network through Docker Swarm | Swarm deployments |
| macvlan | Containers appear with their own MAC addresses on external network | Legacy LAN integrations; host communication limitations |
| ipvlan | Integrates container addressing with an external network under different L2/L3 modes | Planned network integration |

Host mode in Docker Desktop is opt-in in supported versions and is not the same unrestricted native Linux interface access. Overlay, macvlan and ipvlan are not interchangeable with a normal local Compose bridge. Review infrastructure support before using them.

## Packet walk: same network

1. API code opens a connection to a service name such as cache:6379.
2. Docker's embedded DNS on user-defined networks resolves the name to an IP visible on a shared network (typically via 127.0.0.11 resolver inside the container).
3. Socket routing sees the destination as on-link, using eth0.
4. ARP resolves the IPv4 neighbor's MAC address; IPv6 uses neighbor discovery.
5. Frames traverse the veth pair to the bridge and the peer veth, reaching the peer namespace.
6. The peer TCP stack delivers bytes to the socket listening on port 6379.

No host port mapping is required for same-network communication. The built-in default bridge does not offer the same automatic name discovery as a user-defined bridge.

## Packet walk: host → published port

For `-p 127.0.0.1:8080:80`, the mapping accepts connections on host IPv4 loopback port 8080 and sends them to container TCP port 80. On native Linux with default NAT networking, Docker's firewall/forwarding/NAT rules and, where applicable, proxy behavior implement delivery. The packet or proxied connection arrives through the bridge/veth to the container interface. The server must listen on an address reachable from that interface, normally 0.0.0.0:80 rather than only container loopback.

On Desktop, the backend process forwards the host connection into its VM. A host's direct access to container bridge addresses is not guaranteed.

| Expression | Effect |
| --- | --- |
| EXPOSE 80 | Image metadata; no host listening port |
| `-p 8080:80` | Publish TCP port on host addresses by default |
| `-p 127.0.0.1:8080:80` | Restrict IPv4 host listener to loopback in normal current configurations |
| `-p 5353:53/udp` | Map a UDP port, not TCP |
| Compose expose | Document container ports; does not publish them or enforce a firewall |

Do not publish databases/cache by default. Check actual listening interfaces and firewall behavior; older Docker versions have had localhost-publishing edge cases. Current bridge gateway modes also include routed alternatives that do not perform traditional NAT. Do not manually remove Docker-managed firewall rules.

## Packet walk: container → internet

The app resolves a public hostname, selects its default route, and emits packets toward its gateway. In default bridge NAT mode, the host forwards and masquerades the traffic to an available external interface. Return traffic is associated with the original flow. A DNS success does not prove a proxy, VPN, firewall or TLS connection will succeed.

## Experiments

```sh
docker network create net-lab
docker run -d --name lab-web --network net-lab nginx:alpine
docker run --rm --network net-lab alpine:3.22 wget -qO- http://lab-web/
docker network inspect net-lab
docker run --rm --network net-lab alpine:3.22 cat /etc/resolv.conf
docker rm -f lab-web
docker network rm net-lab
```

Success: HTML is returned without -p. Try the same request from an unrelated network: the name should not resolve to lab-web via that network's service discovery.

Advanced native Linux inspection (authorized lab host only): docker network inspect, ip link, ip route, bridge link, bridge fdb show. Use read-only packet tracing only on your own traffic and interfaces. Docker Desktop bridge interfaces are inside its VM.

## References

- [Networking overview](https://docs.docker.com/engine/network/)
- [Bridge driver](https://docs.docker.com/engine/network/drivers/bridge/)
- [Network drivers](https://docs.docker.com/engine/network/drivers/)
- [Publishing ports](https://docs.docker.com/engine/network/port-publishing/)
- [Firewall integration](https://docs.docker.com/engine/network/packet-filtering-firewalls/)
- [Desktop networking](https://docs.docker.com/desktop/features/networking/)
