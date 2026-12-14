# Consistency Guarantees

## 1. System Invariants

- A seat cannot have more than one confirmed booking for the same screening.
- A seat hold must belong to a specific reservation session.
- Expired reservations cannot be converted into confirmed bookings.
- Repeated payment requests must not produce duplicate charges.
- Duplicate messages must not produce duplicate business operations.
- Confirmed bookings must be durably persisted.

## 2. Source of Truth

PostgreSQL is the authoritative source for confirmed bookings, payment records and durable business state.

Redis maintains temporary seat holds and cached availability information. Redis is not the authoritative source for confirmed bookings.

## 3. Consistency Model

Strong consistency is required for:

- Confirmed seat allocation.
- Booking state transitions.
- Payment record updates.

Eventual consistency is acceptable for:

- Cached seat availability.
- Ticket delivery.
- Analytics and reporting.
- Notification delivery.

## 4. Concurrency Control

Redis Lua scripts provide atomic temporary seat-hold operations.

PostgreSQL transactions and unique constraints provide the final guarantee against duplicate confirmed seat allocations.

Reservation ownership must be validated before checkout.

## 5. Message Delivery

RabbitMQ provides at-least-once message delivery.

Consumers must be idempotent and acknowledge messages only after successful processing.

A transactional outbox will ensure that durable business updates and their associated events are recorded atomically.

## 6. Failure Handling

- Redis unavailable: temporarily reject new seat reservations.
- PostgreSQL unavailable: reject operations requiring durable state.
- Payment provider unavailable: fail new checkouts quickly.
- RabbitMQ unavailable: retain pending events in the transactional outbox.
- Worker failure: retry unacknowledged messages.
- Payment succeeds but booking fails: reconcile the payment and issue a refund where appropriate.
- Reservation expires during payment: resolve using the durable checkout state and payment reconciliation process.