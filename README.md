# Detection Rule Engine (DRE)

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Architecture](https://img.shields.io/badge/Architecture-Modular-orange.svg)](docs/ARCHITECTURE.md)

A production-grade, enterprise-scale security detection rule management, compiler, and validation engine. Supports Sigma-like YAML definitions and processes hot-deployment of custom rules inside the event pipeline.

## System Architecture

DRE provides rule catalog persistence, syntax compilation, and validation interfaces to other streaming services.

```
       ┌──────────────────────────────┐
       │   SOC Analyst UI / API Client │
       └──────────────┬───────────────┘
                      │
                      ▼ (REST HTTP JSON APIs)
       ┌──────────────────────────────┐
       │ Detection Rule Engine Service│
       │ - Schema validation & parse  │
       │ - Version control engine     │
       │ - Postgres Catalog store     │
       └──────────────┬───────────────┘
                      │
                      ▼ (Hot Reload Stream Broadcast)
       ┌──────────────────────────────┐
       │     Correlation Engine       │
       │  (Real-Time Event Evaluator) │
       └──────────────────────────────┘
```

## Features

- **Sigma-like DSL Schema**: High-level rule specification using nested YAML logic (AND/OR/NOT selections) mapped directly to target JSON paths.
- **RESTful Rule Catalog**: Full CRUD controller suite allowing security analysts to author, audit, state-toggle, and version rules dynamically.
- **Compile & Sanitize Loop**: Dynamic validation checks to catch broken matching filters or invalid windows before push.
- **Sandbox Testing Sandbox**: Evaluation handler allowing test payloads to run against candidate rules prior to production activation.

## Technology Stack

- **Backend core**: Go 1.21 (Concurrency-safe maps, HTTP router)
- **DSL Compilation**: JSON-to-Struct mapping validation

## Getting Started

### Local Setup
```bash
cd Detection-Rule-Engine
go run main.go
```
The REST API server will bootstrap on port `8082`.
- Fetch Rules Catalog: `GET /api/v1/rules`
- Add New Detections: `POST /api/v1/rules`
