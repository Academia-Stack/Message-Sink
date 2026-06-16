# Load Balancing Algorithms
```mermaid
flowchart TD
    A[Load balancing \n algorithms]
    B[Static]
    C[Dynamic]
    D[Round robin]
    E[Sticky round robin]
    F[Weighted round robin]
    G[Hash IP]
    H[Least request count]
    I[Least latency]

    A --> B
    A --> C
    B --> D
    B --> E
    B --> F
    B --> G  

    C --> H
    C --> I
```
## Round robin
Requests are forwarded to the servers one after another in a fixed cyclic order. If the current request number is $n$ and the number of servers is $p$, let $d = n \bmod p$. The request is sent to server $d$ when $d > 0$; otherwise it is sent to server $p$. This algorithm is simple and works well when all servers have similar capacity and the requests have roughly similar cost.
## Weighted round robin
In weighted round robin, each server is assigned a weight that represents its relative capacity. Servers with higher weight receive more requests, but the requests are still distributed cyclically across all servers according to those weights.

Example:
Let there be 3 servers: $A$, $B$, and $C$ with weights $6$, $3$, and $1$. In one cycle of 10 requests, 6 requests are sent to $A$, 3 to $B$, and 1 to $C$. The next cycle follows the same proportion. This approach is useful when servers do not have the same processing power.
## Sticky Round robin
Sticky round robin combines session persistence with round robin selection. A new client is assigned to a server using round robin, and after that the same client continues to be sent to the same server for the duration of the session or until the persistence rule expires.

This is useful for stateful applications, such as shopping carts or user sessions, where sending later requests to a different server could lose session-specific data unless that data is shared externally.
## Hash algorithm
In hash-based load balancing, a hash value is computed from a client attribute such as the IP address, session ID, or URL. That hash is then mapped to one of the $p$ servers, often by using the remainder operation.

This tends to send the same client to the same server as long as the server pool does not change, which helps with persistence. However, it does not guarantee a unique server for every unique user, and when servers are added or removed, many mappings may change unless a technique such as consistent hashing is used.

## Least request count (Least connections)
Least request count is a dynamic load balancing algorithm. Each incoming request is sent to the server that currently has the fewest active requests (or open connections).

Because the decision is based on real-time server load, this method usually performs better than round robin when request durations are uneven. A busy server naturally receives fewer new requests until its active count drops.

Example:
If server $A$ has 12 active requests, $B$ has 5, and $C$ has 7, the next request is sent to $B$.

## Least latency
Least latency is also a dynamic algorithm. The load balancer measures response time (latency) of each server and forwards new requests to the server with the lowest recent latency.

This approach is useful when network conditions or server performance fluctuate, because it adapts to actual responsiveness instead of only counting requests.

Example:
If observed average latency is $A=40\text{ ms}$, $B=22\text{ ms}$, and $C=30\text{ ms}$, the next request is sent to $B$.
***
## Summary
- Static algorithms (round robin, weighted round robin, sticky round robin, hash) are simple and have low overhead.
- Dynamic algorithms (least request count, least latency) adapt better to changing traffic and server health, but require continuous monitoring.
***
