# Ainyx Project

## 📂 Folder Structure

```
Ainyx/
├── cmd/
│   └── server/
│       ├── main.go
│       └── .env           <-- ⚠️ Create your .env file here!
├── config/
│       └── config.go
├── db/
│       ├── db.go
│       └── migrate.go
├── internal/
│   ├── handler/
│   ├── logger/
│   ├── middleware/
│   ├── models/
│   ├── repository/
│   ├── routes/
│   └── service/
├── .gitignore
├── go.mod
└── go.sum
```

## ⚙️ Setup & Installation

1. **Clone the repository**
2. **Environment Setup**
    * Navigate to `cmd/server/`
    * Create a `.env` file (peer to `main.go`)
    * Add your environment variables (DB credentials, etc.)

3. **Install Dependencies**

    ```bash
    go mod tidy
    ```

## 🚀 How to Run

Navigate to the server directory and run the application:

```bash
cd cmd/server
go run main.go
```
