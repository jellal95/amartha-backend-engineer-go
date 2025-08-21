# Loan Service - Golang Clean Architecture

## 📌 Description
This is a simple **Loan Management Service** built using Golang with **Clean Architecture** approach.  
It provides APIs to manage the lifecycle of loans:

- Create Loan
- Approve Loan
- Invest Loan
- Disburse Loan
- Get Loan by ID

The project is structured with separation of concerns between **delivery (handlers)**, **use cases**, **repositories**, and **entities**.

---

## 🏛️ Architecture

[Clean Architecture]

1. External system (HTTP client) performs request.
2. Delivery layer parses request → builds `Model`.
3. Delivery calls Use Case with the Model.
4. Use Case builds `Entity` for business logic.
5. Use Case calls Repository with Entity.
6. Repository performs DB operations using Entity.
7. Database stores the loan data.
8. Use Case prepares response Model.
9. Delivery returns response to client.

---

## ⚙️ Tech Stack

- **Language**: [Golang](https://github.com/golang/go)
- **Database**: [MySQL](https://github.com/mysql/mysql-server)

---

## 📚 Framework & Libraries

- [GoFiber](https://github.com/gofiber/fiber) (HTTP Framework)
- [GORM](https://github.com/go-gorm/gorm) (ORM)
- [Viper](https://github.com/spf13/viper) (Configuration)
- [golang-migrate](https://github.com/golang-migrate/migrate) (Database Migration)
- [Validator v10](https://github.com/go-playground/validator) (Validation)
- [Logrus](https://github.com/sirupsen/logrus) (Logger)
- [Confluent Kafka Go](https://github.com/confluentinc/confluent-kafka-go) (Kafka client, optional)

---

## 🔧 Configuration

All configuration is located in `config.json`.

Example:

```json
{
  "app": {
    "name": "test-amartha-backend-go-loan-api"
  },
  "web": {
    "prefork": false,
    "port": 3001
  },
  "log": {
    "level": 6
  },
  "database": {
    "username": "root",
    "password": "examplepassword",
    "host": "localhost",
    "port": 33062,
    "name": "test_amartha_backend_go_loan_api",
    "pool": {
      "idle": 10,
      "max": 100,
      "lifetime": 300
    }
  }
}
