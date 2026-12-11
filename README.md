# Event Management and Ticket Booking System

A REST API developed using **Go, Gin, PostgreSQL and Ent ORM** to manage events, venues, attendees and ticket bookings.

This project was developed as part of a backend development assessment, applying concepts such as layered architecture, database relationships, ORM operations, validation and transaction management.

## 1. Features

- **Event Management:** Create, view, update, delete, search and filter events.
- **Venue Management:** Manage venues and validate event capacity against venue capacity.
- **Attendee Management:** Register and update attendees with email validation and duplicate prevention.
- **Ticket Booking:** Book and cancel tickets while maintaining ticket availability.
- **Event Queries:** Retrieve upcoming, available and fully booked events.
- **Booking Queries:** View bookings by event or attendee and calculate ticket statistics.

## 2. Technologies Used

| Technology | Purpose |
|---|---|
| Go | Backend programming |
| Gin | REST API framework |
| PostgreSQL | Database |
| Ent ORM | Database operations and schema management |
| Postman | API testing |
| pgAdmin | Database management |

## 3. Project Architecture

The application follows a layered architecture:

- **Handler:** Handles HTTP requests and JSON responses.
- **Service:** Contains business logic and validation.
- **Repository:** Handles database operations using Ent ORM.
- **Model:** Contains application data structures.
- **Database:** Manages PostgreSQL connections and schema migrations.

## 4. Project Structure

```text
event-management-system/
│
├── docs/
│   └── er-diagram.png
│
├── ent/
│   └── schema/
│       ├── venue.go
│       ├── event.go
│       ├── attendee.go
│       └── booking.go
│
├── internal/
│   ├── database/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   └── model/
│
├── routes/
│   └── routes.go
│
├── postman/
├── main.go
├── go.mod
├── go.sum
└── README.md
```

## 5. Database Design

The application uses PostgreSQL with four main entities:

- **Venue:** Stores venue details and maximum capacity.
- **Event:** Stores event details, schedule and ticket availability.
- **Attendee:** Stores attendee registration information.
- **Booking:** Stores ticket booking details and status.

### Relationships

- One venue can have multiple events.
- One event can have multiple bookings.
- One attendee can make multiple bookings.

Primary keys, foreign keys, unique constraints and check constraints help maintain data integrity.

### ER Diagram

![Event Management System ER Diagram](docs/er-diagram.png)

## 6. Database Setup

Create a PostgreSQL database:

```sql
CREATE DATABASE event_management;
```

Configure the connection in Windows PowerShell:

```powershell
$env:DATABASE_URL = "host=localhost port=5432 user=postgres password=YOUR_PASSWORD dbname=event_management sslmode=disable"
```

Replace `YOUR_PASSWORD` with your PostgreSQL password.

## 7. Installation and Execution

Clone the repository:

```bash
git clone YOUR_GITHUB_REPOSITORY_URL
```

Navigate to the project:

```bash
cd event-management-system
```

Install dependencies:

```bash
go mod tidy
```

Set the `DATABASE_URL` environment variable as explained above.

Start the application:

```bash
go run main.go
```

The server runs at:

`http://localhost:8080`

### Health Check

`GET http://localhost:8080/health`

Returns the API status and database connection status.

Ent automatically creates or updates the database schema when the application starts.

## 8. API Documentation

Base URL: `http://localhost:8080`

### Venue APIs

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/venues` | Create venue |
| GET | `/api/venues` | List venues |
| GET | `/api/venues/:id` | Get venue |
| PUT | `/api/venues/:id` | Update venue |
| DELETE | `/api/venues/:id` | Delete venue |

### Event APIs

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/events` | Create event |
| GET | `/api/events` | List, search and filter events |
| GET | `/api/events/:id` | Get event |
| PUT | `/api/events/:id` | Update event |
| DELETE | `/api/events/:id` | Delete event |
| GET | `/api/events/upcoming` | Upcoming events |
| GET | `/api/events/available` | Events with available tickets |
| GET | `/api/events/fully-booked` | Fully booked events |

### Attendee APIs

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/attendees` | Register attendee |
| GET | `/api/attendees` | List attendees |
| GET | `/api/attendees/:id` | Get attendee |
| PUT | `/api/attendees/:id` | Update attendee |

### Booking APIs

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/bookings` | Create booking |
| GET | `/api/bookings/:id` | Get booking |
| GET | `/api/bookings/attendee/:attendeeId` | Bookings by attendee |
| GET | `/api/bookings/event/:eventId` | Bookings by event |
| PATCH | `/api/bookings/:id/cancel` | Cancel booking |
| GET | `/api/bookings/event-ticket-totals` | Ticket totals per event |
| GET | `/api/bookings/attendees-with-max-tickets` | Attendees with maximum tickets |

## 9. Validation and Error Handling

The application validates:

- Required fields and email formats.
- Duplicate attendee emails.
- Event dates and capacity.
- Venue, event and attendee references.
- Positive ticket quantities.
- Ticket availability and booking limits.
- Invalid and malformed JSON requests.

Meaningful error responses are returned for failed operations.

## 10. Transaction Management

Database transactions are used during ticket booking and cancellation.

- Ticket availability is checked before booking.
- Available tickets are reduced when a booking is confirmed.
- Booking records and ticket updates are committed together.
- Failed operations are rolled back.
- Cancelled bookings restore the corresponding ticket quantity.
- Repeated cancellation is prevented.

## 11. Required Queries

The following operations are implemented:

1. List upcoming events.
2. Find events with available tickets.
3. Retrieve bookings for an event.
4. Retrieve bookings by attendee.
5. Calculate total tickets booked per event.
6. Find fully booked events.
7. Find attendees who booked the maximum number of tickets.

## 12. Testing

The APIs were tested using Postman, covering successful operations and validation failures, including:

- Event and venue capacity validation.
- Duplicate email registration.
- Invalid references and event dates.
- Successful booking and cancellation.
- Prevention of overbooking.
- Ticket availability restoration.
- Required database queries.

The Postman collection and screenshots of successful and failed requests are included in the submission.