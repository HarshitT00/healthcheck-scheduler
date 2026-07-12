# ⏱️ Health Scheduler

[![Go Reference](https://pkg.go.dev/badge/github.com/HarshitT00/health-scheduler.svg)](https://pkg.go.dev/github.com/HarshitT00/health-scheduler)
[![Go Report Card](https://goreportcard.com/badge/github.com/HarshitT00/health-scheduler)](https://goreportcard.com/report/github.com/HarshitT00/health-scheduler)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A production-grade, highly concurrent health check scheduling engine written in Go.

Health Scheduler is designed to monitor thousands of applications, microservices, and infrastructure components simultaneously. It leverages Go's native M:N goroutine scheduling and a polymorphic Strategy Registry to execute varied health checks (HTTP, Kubernetes, etc.) without blocking or leaking resources.

---

## ✨ Features

* **Extreme Concurrency:** Spawns isolated, lightweight worker goroutines for every registered target, fanning results into a central monitor via channels.
* **Polymorphic API:** A single `/api/targets` endpoint intelligently routes completely different configuration payloads using json.RawMessage.
* **Strategy Registry Pattern:** Drop in new health check types (Database, gRPC, Redis) without ever modifying the core engine or API routing layer.
* **Blast-Radius Containment:** Built-in panic recovery (recover) inside workers ensures a failing custom strategy never crashes the main scheduler.
* **Graceful Shutdown:** Implements context and WaitGroups to ensure active network requests are cleanly resolved or terminated before the server stops.

---

## 📦 Installation

To use the core scheduler and healthcheck packages in your own Go project:

    go get github.com/HarshitT00/health-scheduler

---

## 🚀 Quick Start

### 1. Booting the Engine

You can start the scheduler and the API server with a few lines of code. Run this from the root of your project:

    go run cmd/scheduler/main.go

*(Note: The main.go file initializes the in-memory storage, boots the background scheduling engine, and starts the API server on port 8080).*

### 2. Registering Targets Dynamically

Once the server is running, you can register new targets using the API.

**Register an HTTP check:**

    curl -X POST http://localhost:8080/api/targets \
    -H "Content-Type: application/json" \
    -d '{
      "name": "payment-api",
      "type": "http",
      "interval_seconds": 15,
      "config": {
        "url": "https://api.payment.internal/healthz",
        "method": "GET",
        "timeout_seconds": 5
      }
    }'

**Register a Kubernetes Pod check** (using the exact same endpoint):

    curl -X POST http://localhost:8080/api/targets \
    -H "Content-Type: application/json" \
    -d '{
      "name": "auth-worker-node",
      "type": "kubernetes",
      "interval_seconds": 30,
      "config": {
        "namespace": "production",
        "resource_kind": "Pod",
        "resource_name": "auth-worker-1"
      }
    }'

---

## 🛠️ Architecture & Extensibility 

This project strictly adheres to the Open/Closed Principle. 

### Project Structure
* **internal/healthcheck**: Core domain models and the Strategy Registry.
* **internal/scheduler**: The concurrency engine (workers, tickers, and channels).
* **internal/api**: The web delivery layer handling polymorphic JSON validation.
* **internal/storage**: Repository interfaces for easy migration from In-Memory to databases like PostgreSQL or Redis.

### Adding a New Strategy
To add a brand new health check strategy (e.g., a Redis Pinger), you do not need to touch the API, the Scheduler, or the Models. Simply create a new file in internal/healthcheck and register your factory function in the init() block:

    package healthcheck
    
    import (
        "context"
        "encoding/json"
    )
    
    func init() {
        // The moment the app boots, this strategy is automatically available to the API!
        RegisterStrategy("redis", NewRedisCheckerFromJSON)
    }
    
    // ... implement your Checker logic here

---

## 🤝 Contributing

Contributions are welcome! Whether it's adding new built-in strategies (Database, TCP, gRPC), improving the storage interfaces, or fixing bugs:

1. Fork the Project
2. Create your Feature Branch (git checkout -b feature/AmazingFeature)
3. Commit your Changes (git commit -m 'Add some AmazingFeature')
4. Push to the Branch (git push origin feature/AmazingFeature)
5. Open a Pull Request

---

## 📄 License

Distributed under the MIT License. See the LICENSE file for more information.
