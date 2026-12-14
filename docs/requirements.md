# System Requirements

## 1. System Overview

The Cinema Booking System is a scalable backend service that allows customers to discover movies, view showtimes, reserve seats, make payments and receive booking confirmations.

## 2. Functional Requirements

- FR-01: Users can browse available movies.
- FR-02: Users can search cinemas by location.
- FR-03: Users can view available showtimes.
- FR-04: Users can view seat availability for a screening.
- FR-05: Users can temporarily reserve one or more seats.
- FR-06: Seat reservations automatically expire after five minutes.
- FR-07: Users can make payments for reserved seats.
- FR-08: Users receive booking confirmations and tickets.
- FR-09: Users can retrieve their booking history.
- FR-10: Administrators can manage cinemas, movies and screenings.
- FR-11: The system supports eligible cancellations and refunds.

## 3. Non-Functional Requirements

- NFR-01: The system must prevent double booking.
- NFR-02: The system should support 99.9% availability.
- NFR-03: Read endpoints should achieve p95 latency below 200 ms.
- NFR-04: Seat reservation endpoints should achieve p95 latency below 300 ms.
- NFR-05: Payment and booking operations must be idempotent.
- NFR-06: Application servers must support horizontal scaling.
- NFR-07: Confirmed bookings must survive application restarts.
- NFR-08: The system must expose structured logs, metrics and distributed traces.

## 4. Out of Scope

- Movie recommendations.
- Dynamic ticket pricing.
- Loyalty and reward programmes.
- Food and beverage ordering.
- Third-party cinema marketplace integrations.