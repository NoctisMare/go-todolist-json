# Go TodoList JSON

A lightweight, terminal-based Todo List application built with **Go (Golang)** that stores tasks locally in JSON files.

Manage your daily tasks directly from your terminal with a simple command-line experience. No database required — your tasks are stored persistently in JSON files.

## ✨ Features

- **Terminal-Based:** Manage tasks directly from the command line.
- **JSON Storage:** Saves tasks in JSON files.
- **Persistent Data:** Tasks remain available between application runs.
- **Lightweight:** Built with Go without requiring an external database.
- **Simple & Fast:** Minimal design focused on productivity.
- **Local Storage:** Your data stays on your machine.

## 🛠️ Built With

- [Go](https://go.dev/) – Programming language.
- JSON – Data storage format.

## 📦 Installation

### Prerequisites

Make sure you have [Go installed](https://go.dev/dl/) on your machine.

Check your Go installation:

```bash
go version
```

### Clone the Repository

```bash
git clone https://github.com/NoctisMare/go-todolist-json.git
```

Navigate into the project directory:

```bash
cd go-todolist-json
```

## 🚀 Usage

Start the application from your terminal:

```bash
go run cmd/todo/main.go
```

Follow the terminal instructions to manage your todo list.

> **Note:** Available commands depend on the current implementation.

## 💾 Data Storage

This application uses JSON files to store todo list data locally.

Example JSON structure:

```json
[
  {
    "id": 1,
    "title": "Learn Go",
    "completed": false
  },
  {
    "id": 2,
    "title": "Build a CLI application",
    "completed": true
  }
]
```

Tasks are saved and loaded without requiring an external database.

## 📁 Project Structure

```text
go-todolist-json/
├── cmd
│   └── todo
│       └── main.go
├── data
│   └── todos.json
└── internal
    ├── input
    │   └── input.go
    ├── storage
    │   └── json.go
    ├── terminal
    │   └── clear.go
    └── todo
        └── todo.go
```

_The structure above is an example and may vary depending on your implementation._

## 🎯 Project Goals

This project demonstrates fundamental Go programming concepts:

- File handling in Go.
- JSON encoding and decoding.
- Structs and data modeling.
- Command-line application development.
- Reading and writing persistent data.

## 🔮 Future Improvements

- [ ] Add task priorities.
- [ ] Add due dates and reminders.
- [ ] Add task search and filtering.
- [ ] Improve terminal UI.
- [ ] Add task categories.
- [ ] Add unit tests.

## 🤝 Contributing

Contributions, suggestions, and improvements are welcome!

1. Fork the repository.
2. Create a new branch.
3. Make your changes.
4. Commit your changes.
5. Open a Pull Request.

## 📄 License

This project is open-source. Feel free to use, modify, and learn from it.

---

<p align="center">
  Built with ❤️ and Go.
</p>
