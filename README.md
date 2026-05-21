# Consistent Hashing

What problem does consistent hashing solve, how does it work, and how can you implement it in a real system?

While preparing for system design interviews or building distributed systems, you will inevitably come across consistent hashing. It is a foundational algorithm used to distribute data across a cluster of servers efficiently.

There are thousands of resources online that explain it, yet many are overly academic. In this deep dive, we will give a hyper-focused overview of consistent hashing, including the problem it solves, how it works, and how it is implemented in this repository using Go.

## Consistent Hashing via an Example

Let us build up our intuition via a motivating example. Imagine you are designing a ticketing system. Initially, your system is simple:
- One database storing all event data
- Clients making requests to fetch event information
- Everything works smoothly at first

```mermaid
graph LR
    Client1[Client] --> DB[(Database)]
    Client2[Client] --> DB
    Client3[Client] --> DB
```

But success brings challenges. As your platform grows popular and hosts more events, a single database can no longer handle the load. You need to distribute your data across multiple databases, a process called sharding.

The question we need to answer is: How do we know which events to store on which database instance?

## First Attempt: Simple Modulo Hashing

The most straightforward approach to distribute data across multiple databases is modulo hashing.
1. We take the event ID and run it through a hash function, which converts it into a number.
2. We take that number and perform the modulo operation (`%`) with the number of databases.
3. The result tells us which database should store that event.

In code, it looks like this:
```go
database_id = hash(event_id) % number_of_databases
```

For a concrete example with 3 databases:
```mermaid
graph LR
    E1[Event #1234] -->|hash % 3 = 1| D1[(Database 1)]
    E2[Event #5678] -->|hash % 3 = 0| D0[(Database 0)]
    E3[Event #9012] -->|hash % 3 = 2| D2[(Database 2)]
```

This works well until you want to add a fourth database instance. You naively run the modulo operation with 4 instead of 3. But changing the hash function changes which database instance almost every event is stored on.

For example, event #1234 used to map to Database 1, but now, `hash(1234) % 4 = 0`, so that data needs to be moved to Database 0. Most of your data needs to be redistributed across all database instances, causing massive unnecessary data movement, spikes in database load, and slow response times. A similar massive redistribution occurs if a database goes down.

## Enter Consistent Hashing

Consistent hashing is a technique that solves the problem of data redistribution when adding or removing an instance. The key insight is to arrange both our data and our databases in a circular space, often called a "hash ring."

```mermaid
graph LR
    H0((0)) --> DB1[(DB1: 10)]
    DB1 --> H25((25))
    H25 --> DB2[(DB2: 30)]
    DB2 --> H50((50))
    H50 --> DB3[(DB3: 65)]
    DB3 --> H75((75))
    H75 --> DB4[(DB4: 90)]
    DB4 --> H0
```

Here is how it works:
1. We create a hash ring with a fixed number of points. In reality, a hash ring usually has a hash space of `0` to `2^32 - 1`.
2. We place our database nodes on the hash ring.
3. To know which database an event should be stored on, we hash the event ID. We then find the hash value on the ring and move clockwise until we find a database instance.

### Adding and Removing Nodes
When adding a new fifth instance (e.g., at position 80), only events hashing between 75 and 80 need to move to the new database. The rest stay exactly where they are! We only move a small fraction of our events. Similarly, if DB2 fails, its events map clockwise to DB3, and everything else stays put.

## Virtual Nodes

There is still one problem: if DB2 fails, DB3 takes on all of its load, effectively doubling its traffic. We prefer to spread the load more evenly so no single database is overloaded.

The solution is to use "virtual nodes". Instead of putting each physical database at just one point on the ring, we put it at multiple points by hashing different variations of the database name (like `DB1#0`, `DB1#1`).

```mermaid
graph LR
    DB1_1[(DB1-vn1)] --> DB3_2[(DB3-vn2)]
    DB3_2 --> DB2_1[(DB2-vn1)]
    DB2_1 --> DB4_2[(DB4-vn2)]
    DB4_2 --> DB1_2[(DB1-vn2)]
    DB1_2 --> DB3_1[(DB3-vn1)]
    DB3_1 --> DB1_1
```

Now, when Database 2 fails, the events assigned to its various virtual nodes redistribute evenly among Database 1, Database 3, and Database 4. The more virtual nodes you use per database, the more evenly distributed the load becomes.

## Addressing Hot Spots

Consistent hashing distributes keys evenly, not traffic. If a key is exceedingly popular, its designated node can be overwhelmed. Real systems solve this via:
- **Read Replicas**: Replicate popular keys across multiple nodes.
- **Key-Space Salting**: Append random suffixes to hot keys so they hash to different nodes.

## Implementation in this Repository

This repository provides an efficient implementation of consistent hashing with virtual nodes in Go.

### Key Components

- **[virtual_node.go](virtual_node.go)**: Contains the central `HashRing` structure.
  - **Hashing Strategy**: Uses Go's built-in `hash/fnv` (FNV-1a 32-bit), which is extremely fast and provides good uniform distribution for routing keys. 
  - **Virtual Nodes Integration**: Driven by a `replicas` parameter. `AddNode` iterates over the replica count, appending `#{index}` to the node URI and hashing it to spread points across the ring.
  - **Fast Routing**: Instead of iterating through all nodes to find the next clockwise server, we maintain a `sortedHashes` slice. To resolve a node, `GetNode` performs a binary search (`sort.Search`) offering $O(\log N)$ lookup performance.
- **[main.go](main.go)**: Demonstrates setting up a ring with 7 servers, 100 replicas each, and prints out the load distribution.

### How to Run

You can test the implementation using the provided demo program.

1. Ensure Go is set up:
```bash
go mod tidy
```

2. Run the code:
```bash
go run main.go virtual_node.go
```

**Expected Output:**
```text
Nodes: [192.168.0.246:11212 192.168.0.247:11212 192.168.0.248:11212 192.168.0.249:11212 192.168.0.250:11212 192.168.0.251:11212 192.168.0.252:11212]
Key 'my-key' maps to: 192.168.0.252:11212

--- Virtual node count ---
192.168.0.246:11212: 100
192.168.0.247:11212: 100
192.168.0.248:11212: 100
192.168.0.249:11212: 100
192.168.0.250:11212: 100
192.168.0.251:11212: 100
192.168.0.252:11212: 100

--- Ring layout (clockwise) ---
Hash:   20004523 -> 192.168.0.247:11212
Hash:   49673966 -> 192.168.0.252:11212
...
```

## Conclusion

Consistent hashing is an elegant algorithm that revolutionized distributed systems. While the implementation details can get mathematically dense, the core concept is beautifully simple: arrange everything in a circle, use virtual nodes to distribute scale, and approach lookups with efficiency. This project aims to show exactly how that is achieved under the hood!

## References

- [Hello Interview: Consistent Hashing](https://www.hellointerview.com/learn/system-design/core-concepts/consistent-hashing)