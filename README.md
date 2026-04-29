# jobseek

Educational GraphQL API POC demonstrating gqlgen + Temporal integration.

GraphQL mutations trigger Temporal workflows. A Temporal schedule sends a daily email digest of job fit reports.

## Architecture

```
GraphQL (gqlgen)
  ├── mutation createJob          → stores in memory
  ├── mutation createCandidate    → stores in memory
  └── mutation createJobFitReport → triggers Temporal workflow
                                        └── activity: Claude API scores candidate vs job
                                              → score, details, years_exp_match

Temporal schedule (0 9 * * *)
  └── SendDailyReport workflow
        └── activity: SendDailyEmail (logs report digest — no real SMTP in POC)
```

## Schema

```graphql
type Job {
  id: ID!
  title: String!
  job_description: String!
  reports(limit: Int): [JobFitReport!]!
}

type Candidate {
  id: ID!
  name: String!
  resume_txt: String!
  oneliner: String!           # truncated resume summary
}

type JobFitReport {
  id: ID!
  score: Int!                 # 0–100 fit score from Claude
  details_txt: String!
  years_exp_match: Boolean!
  job_id: ID!
  job: Job!
  candidate_id: ID!
  candidate: Candidate!
}

type Query {
  jobs(limit: Int): [Job!]!
  job(id: ID!): Job
  jobFitReports: [JobFitReport!]!
}

type Mutation {
  createJob(title: String!, job_description: String!): Job!
  createCandidate(name: String!, resume_txt: String!): Candidate!
  createJobFitReport(job_id: ID!, candidate_id: ID!): JobFitReport!
}
```

## Run

### GraphQL server

```bash
go run server.go
# playground at http://localhost:8080
```

Set `PORT` to override 8080:

```bash
PORT=8090 go run server.go
```

### Temporal worker

Requires a running Temporal server (default `localhost:7233`).

```bash
# start Temporal dev server
temporal server start-dev

# start worker
go run ./temporal/worker/main.go
```

Set `ANTHROPIC_API_KEY` for the fit report activity to call Claude:

```bash
export ANTHROPIC_API_KEY=sk-ant-...
go run ./temporal/worker/main.go
```

Without `ANTHROPIC_API_KEY` or without a Temporal server, `createJobFitReport` still works — it returns a placeholder report with `score: 0`.

## Example queries

```graphql
mutation {
  createJob(title: "Senior Go Engineer", job_description: "5+ years Go, distributed systems") {
    id title
  }
}

mutation {
  createCandidate(name: "Alice", resume_txt: "7 years Go, built distributed pipelines at scale") {
    id name oneliner
  }
}

mutation {
  createJobFitReport(job_id: "<job-id>", candidate_id: "<candidate-id>") {
    score details_txt years_exp_match
    job { title }
    candidate { name }
  }
}

query {
  jobs {
    id title
    reports { score details_txt }
  }
}
```

## Project structure

```
├── server.go                          # HTTP entry point
├── gqlgen.yml                         # gqlgen config
├── graph/
│   ├── schema/
│   │   ├── root.graphqls
│   │   ├── job.graphqls
│   │   ├── candidate.graphqls
│   │   └── jobfitreport.graphqls
│   ├── model/
│   │   ├── models.go                  # package placeholder
│   │   └── models_gen.go              # GENERATED — do not edit
│   ├── generated.go                   # GENERATED — do not edit
│   ├── resolver.go                    # DI root: in-memory store + Temporal client
│   ├── job.resolvers.go
│   ├── candidate.resolvers.go
│   └── jobfitreport.resolvers.go
└── temporal/
    ├── client/client.go               # Temporal client constructor + task queue
    ├── worker/main.go                 # Worker entry point
    ├── workflows/
    │   ├── create_job_fit_report.go
    │   └── send_daily_report.go
    └── activities/
        ├── generate_fit_report.go     # Claude API → score/details/years_exp_match
        └── send_daily_report.go       # Email digest (logs to stdout in POC)
```

## Regenerate GraphQL code

After editing schema files:

```bash
go run github.com/99designs/gqlgen generate
```

## Storage

In-memory maps with `sync.RWMutex`. No database — data resets on restart.
