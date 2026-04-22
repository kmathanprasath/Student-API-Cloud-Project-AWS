# Student API - Cloud Infrastructure Project

A full-stack cloud infrastructure project that deploys a Student CRUD REST API on AWS using EC2 instances, an AWS Lambda serverless backend, API Gateway, RDS PostgreSQL, and supporting network/storage resources — all provisioned with Terraform.

![Architecture](aws.png)

---

## Project Overview

This project implements a Student management API with the following AWS infrastructure:

- 2 VPCs (`network-a` and `network-b`) with VPC peering
- Public Nginx reverse proxy (`vm-nginx`) in `network-a`
- Private connect VM (`vm-connect`) in `network-a`
- 2 private app VMs (`vm-app-1`, `vm-app-2`) in `network-b` behind a Network Load Balancer
- AWS RDS PostgreSQL (`project-db`) in `network-b` (no egress internet)
- AWS Lambda functions (GET, POST, PUT, DELETE) exposed via API Gateway
- 2 S3 buckets (1 public, 1 private)

---

## Repository Structure

```
.
├── student_app/            # Go REST API (Gin + GORM) deployed on vm-app-1 & vm-app-2
├── project-studentAPI/     # Go REST API (Gorilla Mux) variant for EC2 deployment
├── get-lambda/             # AWS Lambda - GET all students
├── post-lambda/            # AWS Lambda - POST (create) a student
├── put-lambda/             # AWS Lambda - PUT (update) a student
├── delete-lambda/          # AWS Lambda - DELETE a student
└── aws.png                 # Architecture diagram
```

> The full Terraform IaC lives in a separate `IaC/` directory (see `Project-File-Structure.txt` for the complete layout).

---

## Student API Endpoints

| Method | Path                    | Description            |
|--------|-------------------------|------------------------|
| GET    | `/students`             | Fetch all students     |
| GET    | `/students/{roll_no}`   | Fetch a student by roll number |
| POST   | `/students`             | Create a new student   |
| PUT    | `/students/{roll_no}`   | Update a student       |
| DELETE | `/students/{roll_no}`   | Delete a student       |
| GET    | `/health`               | Health check           |

### Student JSON Schema

```json
{
  "name": "string",
  "roll_no": "string",
  "department": "string"
}
```

---

## Applications

### `student_app/` — EC2 Deployment (Gin + GORM)
Go API using the Gin framework and GORM ORM. Deployed on `vm-app-1` and `vm-app-2`, accessible via the NLB. See [`student_app/README.md`](student_app/README.md).

### `project-studentAPI/` — EC2 Deployment (Gorilla Mux)
Go API using the Gorilla Mux router with raw `database/sql`. See [`project-studentAPI/README.md`](project-studentAPI/README.md).

### Lambda Functions
Each Lambda function handles one HTTP method and connects directly to RDS PostgreSQL. See individual READMEs:
- [`get-lambda/README.md`](get-lambda/README.md)
- [`post-lambda/README.md`](post-lambda/README.md)
- [`put-lambda/README.md`](put-lambda/README.md)
- [`delete-lambda/README.md`](delete-lambda/README.md)

---

## Database

- Engine: PostgreSQL (AWS RDS)
- Database name: `studentdb`
- Table: `students (name, roll_no, department)`
- Located in `network-b -> subnet-d` with no egress internet access

---

## Prerequisites

- Go 1.21+
- AWS CLI configured
- Terraform >= 1.0
- Access to an AWS RDS PostgreSQL instance

---

## Building Lambda Functions

Each Lambda is compiled for Linux ARM64 (AWS Lambda custom runtime):

```bash
cd <lambda-folder>
GOOS=linux GOARCH=arm64 go build -o bootstrap main.go
zip function.zip bootstrap
```

---

## Infrastructure Deployment

Terraform modules are organized under `IaC/tf-infra/`. Deploy in this order:

1. `network/` — VPCs, subnets, gateways, route tables
2. `network/vpc_peering/` — VPC peering between network-a and network-b
3. `database/` — RDS PostgreSQL instance
4. `compute/bastion/` — Bastion/Nginx VM
5. `compute/vm_app/` — App VMs
6. `compute/NLB/` — Network Load Balancer
7. `compute/connect/` — Connect VM
8. `serverless/iam-role/` — IAM roles for Lambda
9. `serverless/lambda/` — Lambda functions
10. `serverless/api-gateway/` — API Gateway
11. `storage/` — S3 buckets

```bash
cd IaC/tf-infra/<module>
terraform init
terraform plan
terraform apply
```
