# Capacity Estimation

## 1. Assumptions

| Metric | Estimated value |
|---|---:|
| Registered users | 1,000,000 |
| Daily active users | 100,000 |
| Daily bookings | 50,000 |
| Number of cinemas | 500 |
| Screens per cinema | 5 |
| Seats per screen | 150 |
| Screenings per screen per day | 5 |
| Read requests per active user | 20 |
| Write requests per successful booking | 3 |
| Peak traffic multiplier | 10x |

## 2. Traffic Estimation

Daily read requests:

100,000 × 20 = 2,000,000

Average read throughput:

2,000,000 / 86,400 ≈ 23 RPS

Peak read throughput: approximately 231 RPS.

Daily write requests:

50,000 × 3 = 150,000

Average write throughput: approximately 1.74 RPS.

Peak write throughput: approximately 17 RPS.

These estimates exclude abandoned checkouts, retries and exceptional traffic spikes.

## 3. Storage Estimation

Assuming each booking and its associated records consume approximately 2 KB:

- Daily booking storage: 100 MB.
- Annual booking storage: 36.5 GB.
- Five-year booking storage: 182.5 GB.

These estimates exclude indexes, logs, backups and other database entities.

## 4. Seat Inventory

500 cinemas × 5 screens × 150 seats × 5 screenings

Total: 1,875,000 screening-seat instances per day.

## 5. Design Implications

- The workload is predominantly read-heavy.
- Seat reservations may experience concentrated contention during popular screenings.
- Redis will support temporary seat holds and frequently accessed data.
- PostgreSQL will maintain durable booking and payment records.
- Asynchronous processing will handle non-critical background operations.
- Load testing will validate the assumed traffic patterns and performance targets.