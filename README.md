# Nucleus Calculator

A Vue + Vite + TypeScript calculator UI styled with shadcn-vue, backed by a Go Fiber API.

## Prerequisites

- Node.js 18+ (20+ recommended)
- Go 1.22+

## Setup

### Backend

```bash
cd backend
go mod tidy
go run .
```

The backend listens on `http://localhost:8080`.

### Frontend

```bash
cd frontend
npm install
npm run dev
```

The Vite dev server runs at `http://localhost:5173` and proxies `/api` to the backend.

## Run Together

Option 1: Start both manually in separate terminals

```bash
cd backend
go run .
```

```bash
cd frontend
npm run dev
```

Option 2: Use VS Code Run and Debug

- Select the configuration named "Full stack: frontend + backend".

## API

`POST /api/calc`

Request:

```json
{ "expression": "12.5*3-2" }
```

Response:

```json
{ "result": 35.5 }
```
