# Experiment 005 observation

Observation is orthogonal to machine wiring. Hardware semantics do not depend on
whether an observer is silent or recording.

Cut 1 records immutable structured events emitted by KY11-D and the KD11-A
console-control surface. Human-readable terminal output is a consumer/presentation
concern and is not the event contract.

This follows the repository's existing architectural distinction: observers say
**what happened**; measurement/probe counters say **how much**. Cut 1 needs the
former. Device metrics may be added only when a later cut has a concrete
measurement requirement.
