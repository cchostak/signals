# ADR-004: PyFlink for Streaming Jobs

**Date**: 2026-05-02
**Status**: Accepted

## Context

Flink jobs need to be written and maintained. The team is more comfortable with Python than Java/Scala. Flink 1.19 has stable PyFlink support.

## Decision

Write Flink jobs in **Python (PyFlink)** rather than Java or Scala.

## Consequences

**Positive**
- Faster iteration on job logic (no compile step)
- pytest for unit testing pure Python logic without a running Flink cluster
- More accessible to team members who know Python but not JVM languages
- ruff for fast linting

**Negative**
- PyFlink has less community content than Java Flink
- Some advanced Flink APIs (e.g. ProcessFunction with complex type info) are more verbose in Python
- Performance: Python UDFs run in a separate process; for CPU-bound work, Java is faster

## Alternatives Considered

- **Java Flink**: More examples, better performance, but heavyweight for small teams
- **Scala Flink**: Concise, but Scala expertise is rare; slow build cycle
- **Apache Spark Structured Streaming**: Familiar to many, but Spark's micro-batch model is less suited to sub-second incident detection
