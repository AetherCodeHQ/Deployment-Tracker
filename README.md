# ⚙️ Deployment Tracker

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-v2.0.0-00ADD8?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![PRs](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)

> Management tool by [AetherCodeHQ](https://github.com/AetherCodeHQ)

`management` `operations` `cli` `golang`

---

## What is Deployment-Tracker?

**Deployment-Tracker** is an operations management tool for automating, tracking, and coordinating development workflows.

## Features

- 🚀 **Zero dependencies** — only Go standard library
- 📦 **Single binary** — compile and run anywhere
- 🔄 **Offline capable** — no internet required

## Installation

```bash
# Clone
git clone https://github.com/AetherCodeHQ/Deployment-Tracker.git
cd Deployment-Tracker

# Build
go build -o deployment-tracker .

# Run
./deployment-tracker [file]
```

### Or directly with `go run`:
```bash
go run main.go [file]
```

## Usage

```bash
# Basic usage
./deployment-tracker [file]
```

### Example Output

```
$ ./deployment-tracker [file]
Deployment Tracker
==================
  %-12s %-10s %-15s %s ago\n
```

## Project Structure

```
Deployment-Tracker/
  main.go          # Entry point (31 lines)
  go.mod            # Go module definition
  go.sum            # Dependency checksums
  README.md         # This file
  LICENSE           # MIT License
  CHANGELOG.md      # Version history
```

## Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see [LICENSE](LICENSE) for details.

---

Built with ❤️ by [AetherCodeHQ](https://github.com/AetherCodeHQ)
