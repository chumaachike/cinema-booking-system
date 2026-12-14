# System Architecture

## High-Level Architecture

```mermaid
flowchart TD
    Client[Web / Mobile Client] --> LB[Load Balancer]
    LB --> API1[Go API Instance 1]
    LB --> API2[Go API Instance 2]

    API1 --> PostgreSQL
    API2 --> PostgreSQL
    API1 --> Redis
    API2 --> Redis
    API1 --> RabbitMQ
    API2 --> RabbitMQ
    API1 --> Payment[Payment Provider]
    API2 --> Payment

    RabbitMQ --> Workers[Background Workers]
    Workers --> PostgreSQL
    Workers --> Notifications
    Workers --> Payment
```

## Architectural Style

Modular monolith with stateless API instances
and independently deployable background workers.

## Communication

- HTTP REST for client-server communication.
- Synchronous calls for seat reservations.
- Synchronous payment initiation.
- Webhooks for payment status updates.
- RabbitMQ for asynchronous background tasks.
