# Job Portal Backend API

A scalable, production-oriented Job Portal REST API built with **Go (Golang), Gin, PostgreSQL, and GORM**. The platform connects job seekers with employers and recruiters through a structured recruitment and application management system.

## Overview

The Job Portal Backend API provides a comprehensive recruitment management solution where candidates can discover opportunities, build professional profiles, upload resumes, and apply for jobs. Employers can manage company profiles, publish vacancies, review applications, shortlist candidates, and coordinate interviews.

The project follows **Clean Architecture principles** with modular domain organization, secure authentication, role-based authorization, and maintainable business logic.

## Key Features

### Authentication & Authorization

- User registration and login
- JWT-based authentication
- Refresh token rotation
- Password hashing
- Email verification
- Password reset
- Role-Based Access Control (RBAC)

### Candidate Management

- Candidate profile management
- Professional experience and education
- Skills and proficiency management
- Resume upload and management
- Profile visibility controls

### Company Management

- Company registration and profiles
- Company verification workflow
- Company information management
- Employer account management

### Job Management

- Create, update, and delete job postings
- Publish and close vacancies
- Employment type management
- Remote, hybrid, and on-site opportunities
- Salary range configuration
- Job expiration and deadline management

### Job Search & Discovery

- Keyword-based search
- Location-based filtering
- Skills-based filtering
- Salary range filtering
- Employment type filtering
- Experience level filtering
- Sorting and pagination

### Application Management

- Apply for job opportunities
- Track application progress
- Withdraw applications
- Shortlist candidates
- Reject applications
- Manage recruitment status

### Interview Management

- Schedule interviews
- Update interview details
- Interview status tracking
- Interview feedback management

### Additional Features

- Saved jobs
- Job alerts
- Email notifications
- In-app notifications
- Company reviews
- Recruitment analytics
- Administrative dashboard
- Audit logging

## Technology Stack

| Category          | Technology              |
| ----------------- | ----------------------- |
| Language          | Go (Golang)             |
| Web Framework     | Gin                     |
| Database          | PostgreSQL              |
| ORM               | GORM                    |
| Authentication    | JWT                     |
| Authorization     | RBAC                    |
| Cache             | Redis                   |
| Background Jobs   | Asynq                   |
| File Storage      | AWS S3                  |
| Validation        | go-playground/validator |
| Logging           | Zap                     |
| API Documentation | Swagger / OpenAPI       |
| Testing           | Go Testing              |
| Containerization  | Docker                  |
| CI/CD             | GitHub Actions          |

## Architecture

The application follows Clean Architecture principles to separate business logic, application services, infrastructure, and HTTP delivery.

```text
job-portal-backend/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── config/
│
├── internal/
│   ├── domain/
│   │   ├── user/
│   │   ├── candidate/
│   │   ├── company/
│   │   ├── job/
│   │   ├── application/
│   │   ├── resume/
│   │   ├── interview/
│   │   └── notification/
│   │
│   ├── repository/
│   ├── service/
│   ├── handler/
│   ├── middleware/
│   ├── routes/
│   ├── validator/
│   └── pkg/
│
├── migrations/
├── docs/
├── tests/
├── scripts/
│
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

## User Roles

| Role      | Responsibilities                                       |
| --------- | ------------------------------------------------------ |
| Candidate | Manage profile, search jobs, apply for jobs            |
| Employer  | Manage companies, publish jobs, review applications    |
| Recruiter | Manage recruitment activities and candidates           |
| Admin     | Manage users, companies, jobs, and platform operations |

## Database Design

The system uses PostgreSQL for relational data management.

### Main Entities

- `users` — User accounts and authentication
- `candidate_profiles` — Candidate information
- `companies` — Company information
- `jobs` — Job postings
- `applications` — Job application records
- `resumes` — Candidate resumes
- `skills` — Skills directory
- `candidate_skills` — Candidate skill relationships
- `job_skills` — Required job skills
- `saved_jobs` — Bookmarked opportunities
- `educations` — Educational qualifications
- `experiences` — Professional experience
- `interviews` — Interview scheduling
- `notifications` — User notifications
- `refresh_tokens` — Refresh token records
- `company_reviews` — Company ratings and reviews
- `job_alerts` — Personalized job alerts
- `reports` — User-generated reports

## API Documentation

**Base URL:**

```text
http://localhost:8080/api/v1
```

### Authentication

| Method | Endpoint                | Description            |
| ------ | ----------------------- | ---------------------- |
| POST   | `/auth/register`        | Register account       |
| POST   | `/auth/login`           | Authenticate user      |
| POST   | `/auth/refresh`         | Refresh access token   |
| POST   | `/auth/logout`          | Logout                 |
| POST   | `/auth/forgot-password` | Request password reset |
| POST   | `/auth/reset-password`  | Reset password         |
| POST   | `/auth/verify-email`    | Verify email           |

### Candidate

| Method | Endpoint                    | Description        |
| ------ | --------------------------- | ------------------ |
| GET    | `/candidates/me`            | Get own profile    |
| PUT    | `/candidates/me`            | Update profile     |
| GET    | `/candidates/{id}`          | Get public profile |
| POST   | `/candidates/me/skills`     | Add skills         |
| POST   | `/candidates/me/education`  | Add education      |
| POST   | `/candidates/me/experience` | Add experience     |

### Companies

| Method | Endpoint          | Description     |
| ------ | ----------------- | --------------- |
| POST   | `/companies`      | Create company  |
| GET    | `/companies`      | List companies  |
| GET    | `/companies/{id}` | Company details |
| PUT    | `/companies/{id}` | Update company  |
| DELETE | `/companies/{id}` | Delete company  |

### Jobs

| Method | Endpoint             | Description |
| ------ | -------------------- | ----------- |
| POST   | `/jobs`              | Create job  |
| GET    | `/jobs`              | List jobs   |
| GET    | `/jobs/{id}`         | Job details |
| PUT    | `/jobs/{id}`         | Update job  |
| DELETE | `/jobs/{id}`         | Delete job  |
| PATCH  | `/jobs/{id}/publish` | Publish job |
| PATCH  | `/jobs/{id}/close`   | Close job   |

### Applications

| Method | Endpoint                      | Description               |
| ------ | ----------------------------- | ------------------------- |
| POST   | `/jobs/{id}/applications`     | Apply for job             |
| GET    | `/applications/me`            | My applications           |
| GET    | `/applications/{id}`          | Application details       |
| PATCH  | `/applications/{id}/withdraw` | Withdraw application      |
| GET    | `/jobs/{id}/applications`     | View applicants           |
| PATCH  | `/applications/{id}/status`   | Update application status |

### Saved Jobs

| Method | Endpoint          | Description      |
| ------ | ----------------- | ---------------- |
| POST   | `/jobs/{id}/save` | Save job         |
| DELETE | `/jobs/{id}/save` | Remove saved job |
| GET    | `/saved-jobs`     | List saved jobs  |

### Resumes

| Method | Endpoint                | Description        |
| ------ | ----------------------- | ------------------ |
| POST   | `/resumes`              | Upload resume      |
| GET    | `/resumes`              | List resumes       |
| GET    | `/resumes/{id}`         | Resume details     |
| PATCH  | `/resumes/{id}/default` | Set default resume |
| DELETE | `/resumes/{id}`         | Delete resume      |

### Interviews

| Method | Endpoint                  | Description             |
| ------ | ------------------------- | ----------------------- |
| POST   | `/interviews`             | Schedule interview      |
| GET    | `/interviews`             | List interviews         |
| GET    | `/interviews/{id}`        | Interview details       |
| PUT    | `/interviews/{id}`        | Update interview        |
| PATCH  | `/interviews/{id}/status` | Update interview status |

### Notifications

| Method | Endpoint                   | Description        |
| ------ | -------------------------- | ------------------ |
| GET    | `/notifications`           | List notifications |
| PATCH  | `/notifications/{id}/read` | Mark as read       |
| PATCH  | `/notifications/read-all`  | Mark all as read   |

> Note: This endpoint catalog describes the planned API contract. Actual availability depends on implementation.

## Application Workflow

```text
Candidate Registration
        |
        v
Create Candidate Profile
        |
        v
Search Available Jobs
        |
        v
Submit Application
        |
        v
Employer Reviews Application
        |
        v
Shortlisting
        |
        v
Interview Scheduling
        |
        v
Interview Process
        |
        v
Offer
        |
        v
Hired / Rejected / Withdrawn
```

## Business Rules

1. Each email address must be unique.
2. Only authorized employers can create job postings.
3. Employers can manage only their own companies and jobs.
4. Candidates can apply only once per job.
5. Applications are not accepted for expired or closed jobs.
6. Candidates can withdraw their own applications.
7. Employers can access applications associated with their jobs.
8. Resume ownership must be verified before applying.
9. Application status transitions must be validated.
10. Administrative operations must be auditable.

## Getting Started

### Prerequisites

Make sure you have installed:

- Go 1.23+
- PostgreSQL 15+
- Redis 7+
- Docker and Docker Compose
- Git

### Clone Repository

```bash
git clone https://github.com/alive1258/job-portal-backend.git

cd job-portal-backend
```

### Install Dependencies

```bash
go mod download
```

### Environment Configuration

Create a `.env` file using `.env.example`.

```env
APP_NAME=job-portal-api
APP_ENV=development
APP_PORT=8080

DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=your_password
DATABASE_NAME=job_portal
DATABASE_SSLMODE=disable

JWT_SECRET=your_access_token_secret
JWT_REFRESH_SECRET=your_refresh_token_secret
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

REDIS_HOST=localhost
REDIS_PORT=6379

AWS_REGION=ap-south-1
AWS_S3_BUCKET=your_bucket_name
```

Never commit real secrets or production credentials.

### Start the Application

After configuring PostgreSQL, Redis, and database migrations:

```bash
go run ./cmd/api
```

The API should be available at:

```text
http://localhost:8080
```

### Run with Docker

```bash
docker compose up --build
```

## Testing

Run all tests:

```bash
go test ./...
```

Run tests with coverage:

```bash
go test -cover ./...
```

Generate a coverage profile:

```bash
go test -coverprofile=coverage.out ./...
```

View coverage:

```bash
go tool cover -html=coverage.out
```

## Security

Security is a core consideration throughout the application.

- Secure password hashing using bcrypt or Argon2id.
- JWT access token validation.
- Refresh token rotation and revocation.
- Role-based access control.
- Ownership-based resource authorization.
- Request validation.
- Authentication rate limiting.
- CORS configuration.
- Secure file upload validation.
- SQL injection prevention.
- Audit logging.
- Environment-based secret management.

## Performance & Scalability

The architecture is designed to support future growth through:

- PostgreSQL indexing and query optimization.
- Redis caching.
- Database connection pooling.
- Pagination for large datasets.
- Asynchronous background processing.
- Efficient job search queries.
- Structured logging.
- Horizontal API scaling.

## Development Roadmap

### Phase 1 — Foundation

- [ ] Project initialization
- [ ] Configuration management
- [ ] Database connection
- [ ] Database migrations
- [ ] Authentication and authorization
- [ ] User management

### Phase 2 — Core Recruitment

- [ ] Candidate profiles
- [ ] Company management
- [ ] Job management
- [ ] Job search and filtering
- [ ] Job applications
- [ ] Saved jobs

### Phase 3 — Advanced Recruitment

- [ ] Resume management
- [ ] Interview scheduling
- [ ] Application tracking
- [ ] Notifications
- [ ] Job alerts
- [ ] Company reviews

### Phase 4 — Production Readiness

- [ ] Redis integration
- [ ] Background workers
- [ ] AWS S3 integration
- [ ] Swagger documentation
- [ ] Unit and integration tests
- [ ] Docker deployment
- [ ] GitHub Actions CI/CD
- [ ] Performance optimization
- [ ] Security testing

### Phase 5 — AI-Powered Features

- [ ] AI resume analysis
- [ ] Intelligent job recommendations
- [ ] Candidate-job matching
- [ ] AI job description generation
- [ ] Candidate skill extraction

## Future Improvements

- Real-time application status updates.
- Advanced candidate search.
- Recruitment analytics dashboards.
- Multi-company employer accounts.
- Subscription and premium job listings.
- Payment gateway integration.
- AI-assisted recruitment workflows.

## Engineering Principles

This project emphasizes:

- Clean Architecture
- SOLID principles
- Separation of concerns
- Database normalization
- RESTful API conventions
- Secure authentication
- Maintainable code
- Test-driven development
- Production-oriented engineering

## License

This project is licensed under the MIT License. See the `LICENSE` file for details.

## Author

**Zamirul Kabir Sajib**

Software Engineer | Go | Node.js | Python | PostgreSQL | Backend Engineering

- GitHub: [@alive1258](https://github.com/alive1258)
- LinkedIn: [Zamirul Kabir](https://linkedin.com/in/zamirul-kabir-575a41279/)
- Portfolio: [Personal Portfolio](https://alive1258.github.io/portfolio-zamirul-kabir)

---

_Built with Go, focusing on scalable backend engineering, clean architecture, and real-world recruitment workflows._
