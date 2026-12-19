# 03 — TCP/IP and networking foundations

## Why this matters for Docker

Docker does not replace networking protocols. A containerized process still opens a socket, resolves a hostname, chooses a route and sends packets. The difference is the network namespace and the virtual network between endpoints.

## TCP/IP stack and OSI

| TCP/IP layer | Rough OSI mapping | Examples | Data unit |
| --- | --- | --- | --- |
| Application | 5–7 | HTTP, DNS, TLS (between application and transport) | Application data |
| Transport | 4 | TCP, UDP | TCP segment / UDP datagram |
| Internet | 3 | IPv4, IPv6, ICMP | IP packet |
| Link | 1–2 | Ethernet, Wi-Fi, virtual Ethernet | Frame |

The models are explanatory abstractions; protocols do not always map perfectly. Each layer encapsulates the payload of the layer above. A router forwards IP packets between networks, replacing link-layer framing on each hop; transport ports identify endpoints at the destination.

## Addresses, ports, sockets and routes

- **MAC address:** link-layer identifier used on an Ethernet segment.
- **IP address:** logical network-layer address assigned to an interface.
- **Port:** transport-layer identifier in TCP or UDP; TCP 8080 and UDP 8080 are distinct.
- **Socket:** kernel endpoint used by a process. A TCP connection is identified by protocol plus source/destination addresses and ports.
- **Subnet/CIDR:** prefix specifies network bits; IPv4 /24 leaves eight host bits (256 addresses including network/broadcast in conventional subnets). Docker reserves addresses for its own network needs.
- **Default gateway:** next hop for destinations without a more specific route; longest prefix match selects routes.
- **Loopback:** 127.0.0.1 for IPv4, ::1 for IPv6, referring to the network stack that owns the socket.
- **0.0.0.0:** IPv4 wildcard bind address, not a destination address to use for a client.

Example: on 172.20.0.0/24, API 172.20.0.3 and proxy 172.20.0.2 can exchange frames via the same virtual bridge. Traffic to another subnet needs a route. Addresses are illustrative, not guaranteed Docker assignments.

## TCP handshake and reliability

```mermaid
sequenceDiagram
  participant C as Client (ephemeral port)
  participant S as Server (8080)
  C->>S: SYN (initial sequence)
  S->>C: SYN-ACK
  C->>S: ACK
  C->>S: HTTP request bytes
  S-->>C: HTTP response bytes
  Note over C,S: TCP handles sequence numbers, retransmission and flow control
```

TCP provides an ordered byte stream, not application messages. The kernel tracks sequence numbers and acknowledgments, retransmits lost data, constrains sending using receiver windows and congestion control, and closes the connection using FIN or abruptly with RST. The application still needs deadlines: a connected peer can stop responding, and retries can duplicate a side effect.

UDP sends independent datagrams without built-in delivery, ordering or retransmission guarantees; applications can provide these themselves (e.g. QUIC). DNS commonly uses UDP but also uses TCP and encrypted transports. ICMP ping tests IP reachability, not whether TCP or HTTP is healthy.

## DNS and the request lifecycle

DNS maps a name to records such as IPv4 A and IPv6 AAAA. An application typically uses OS resolver settings or its own resolver, and may cache results. DNS does not open the TCP connection.

When a browser calls http://localhost:8080/:

1. Resolver or hosts file yields a loopback address (possibly IPv6 first).
2. OS picks source address and ephemeral port.
3. TCP opens a connection to the published host port.
4. For plain HTTP, the request is sent, then a response is returned; connections can be reused.
5. With HTTPS, TLS negotiation and certificate validation precede HTTP over TCP (HTTP/3 uses QUIC over UDP instead).

A reverse proxy terminates one client connection and may establish another upstream connection. It is not just a layer-3 router.

## NAT, firewalls and connection tracking

Network address translation rewrites addresses and sometimes ports. SNAT/masquerade commonly rewrites outgoing source addresses so multiple private endpoints can share a host address. DNAT can map an incoming address/port to another endpoint. Connection tracking remembers flow state so replies can be translated consistently. NAT does not by itself authenticate users or encrypt traffic; filtering policy decides which traffic is accepted.

## Diagnostic toolbox

| Question | Tool |
| --- | --- |
| Which address/interfaces exist? | ip addr |
| Which route is selected? | ip route / ip route get ADDRESS |
| Which process listens? | ss -lnt (Linux) |
| Does DNS resolve? | getent hosts NAME / nslookup NAME |
| Is TCP reachable? | nc -vz HOST PORT (where supported) |
| Is HTTP working? | curl -v URL |
| What packets cross an interface? | tcpdump on your authorized disposable lab host |

Separate DNS failure, route failure, timeout, connection refused, TLS errors, HTTP errors and application failure. Do not interpret them as identical failures.

## References

- [RFC 9293: TCP](https://www.rfc-editor.org/rfc/rfc9293)
- [RFC 768: UDP](https://www.rfc-editor.org/rfc/rfc768)
- [RFC 1034: DNS concepts](https://www.rfc-editor.org/rfc/rfc1034)
- [RFC 8446: TLS 1.3](https://www.rfc-editor.org/rfc/rfc8446)
