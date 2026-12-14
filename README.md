# Kafka at Home

A message broker written in Go because apparently using Kafka wasn't enough.

Currently figuring out how to reliably move bytes from point A to point B without losing them, duplicating them, or questioning my life choices.

Features (eventually):

- Message persistence, because RAM is temporary and so is my sanity.
- Replication, because one machine failing shouldn't ruin everyone's day.
- Raft consensus, because apparently agreeing on things is hard.
- Distributed logs, because regular logs weren't complicated enough.
- Fault tolerance, because things will break. It's just a matter of when.

**The goal:** Build a distributed message broker from scratch and slowly discover why Kafka is the way it is.

Built with Go, questionable decisions, and an unhealthy interest in distributed systems.
