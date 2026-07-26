You have roughly **70 preparation hours** before August 31. With one year of experience, **Kredivo Backend Engineer/SDE 1 is the realistic primary target; SDE 2 is a stretch target**. Kredivo’s current Backend Engineer role asks for 1–2 years of experience and strong Go, relational database, DSA, microservices, and communication skills. A recent SDE 2 listing requested 3+ years. [Kredivo Backend Engineer](https://kredivocorp.com/careers/?job=5), [Kredivo SDE 2 listing](https://squarepeg.getro.com/companies/kredivo-group-2/jobs/68812614-backend-engineer-transaction-sde-2)

## Daily routine: 2 hours

* **60 minutes:** DSA problem in Go
* **45 minutes:** backend topic
* **15 minutes:** explain your solution aloud and record mistakes

For every coding problem:

1. Clarify requirements.
2. Explain the brute-force solution.
3. Improve it.
4. Write compilable Go.
5. Test edge cases.
6. State time and space complexity.

## Five-week plan

| Dates        | Main focus                                        | Expected result                 |
| ------------ | ------------------------------------------------- | ------------------------------- |
| Jul 27–Aug 2 | Go, arrays, strings, hash maps, SQL basics        | Strong SDE 1 foundation         |
| Aug 3–9      | Linked lists, stacks, queues, binary search, APIs | Solve easy problems comfortably |
| Aug 10–16    | Trees, graphs, Go concurrency, transactions       | Begin solving medium problems   |
| Aug 17–23    | Microservices, event-driven systems, reliability  | Handle backend design questions |
| Aug 24–30    | Timed practice and mock interviews                | Interview-ready delivery        |
| Aug 31       | Light review only                                 | Calm and rested                 |

### Week 1: Foundations

* Arrays, strings, maps and two-pointer techniques
* Go slices, maps, pointers, interfaces and error handling
* HTTP request lifecycle and REST API design
* SQL joins, normalization and basic indexing
* Prepare a two-minute explanation of your current project

Coding target: **10 easy + 2 medium problems**

### Week 2: Core problem solving

* Linked lists, stacks and queues
* Binary search and sliding window
* Authentication versus authorization
* API validation, pagination and status codes
* Unit tests, mocks and dependency injection
* Database indexes and query execution

Coding target: **7 easy + 5 medium problems**

### Week 3: Go and database depth

* Trees, BFS and DFS
* Goroutines, channels, mutexes and `select`
* `context.Context`, cancellation and timeouts
* Transactions, isolation levels and deadlocks
* Clean architecture and SOLID principles
* Debugging slow APIs and SQL queries

Coding target: **2 easy + 8 medium problems**

### Week 4: Kredivo-relevant backend design

Focus strongly on:

* Event-driven architecture
* Kafka/SQS fundamentals
* At-least-once delivery
* Idempotency
* Retries, exponential backoff and dead-letter queues
* Distributed transactions and eventual consistency
* Rate limiting, caching and observability
* Payment and checkout reliability

Practice designing:

1. Payment/checkout service
2. Loan application service
3. Transaction notification service

Kredivo’s public API includes checkout initiation, transaction identifiers, callbacks, and multiple transaction flows, so payment idempotency and callback handling are especially useful practice areas. [Kredivo API documentation](https://doc.kredivo.com/)

### Week 5: Interview simulation

* Three timed DSA interviews
* Two Go/backend interviews
* Two system-design interviews
* One behavioral interview
* Review mistakes instead of learning many new topics
* Prepare five STAR stories:

  * Difficult bug
  * Production incident
  * Disagreement with a teammate
  * Feature you owned
  * Mistake and lesson learned

## Priority order

1. DSA and problem-solving communication
2. Go fundamentals and concurrency
3. SQL and data modeling
4. HTTP and reliable API design
5. Microservices and event-driven architecture
6. Behavioral and English communication

## Diagnostic exercise

Start with this coding problem:

> Given a string, return the length of the longest substring containing no repeated characters.

Provide:

* Your approach
* Go implementation
* Time and space complexity
* Edge cases

Send me your answer, and I’ll review it as a Kredivo-style interviewer.
